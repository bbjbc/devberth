//go:build windows

package supervisor

import (
	"os"
	"os/exec"
	"syscall"
	"time"
	"unsafe"

	"github.com/bbjbc/devberth/internal/procinfo"
	"github.com/shirou/gopsutil/v4/process"
	"golang.org/x/sys/windows"
)

const jobObjectTerminate = 0x0008

var (
	kernel32          = windows.NewLazySystemDLL("kernel32.dll")
	procOpenJobObject = kernel32.NewProc("OpenJobObjectW")

	// jobHandle stays open for the helper's lifetime; closing it (when the helper dies)
	// kills every process in the job.
	jobHandle windows.Handle
)

// detach starts the helper without a console and outside devberth's process group,
// breaking away from any job devberth itself runs in (a terminal may kill its job on close).
func detach(cmd *exec.Cmd, breakaway bool) {
	flags := uint32(windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS)
	if breakaway {
		flags |= windows.CREATE_BREAKAWAY_FROM_JOB
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags, HideWindow: true}
}

// shellCmd runs a command line through cmd.exe without opening a console window.
// The raw command line is passed as is: cmd.exe does not understand Go's argument quoting.
func shellCmd(line string) *exec.Cmd {
	comspec := os.Getenv("ComSpec")
	if comspec == "" {
		comspec = `C:\Windows\System32\cmd.exe`
	}
	c := exec.Command(comspec)
	c.SysProcAttr = &syscall.SysProcAttr{
		CmdLine:       `"` + comspec + `" /d /s /c "` + line + `"`,
		CreationFlags: windows.CREATE_NO_WINDOW,
		HideWindow:    true,
	}
	return c
}

func jobName(id string) *uint16 {
	p, _ := windows.UTF16PtrFromString("devberth-" + id)
	return p
}

// enterJob puts the helper (and so every process it starts) into a named job
// that is killed as a whole when its last handle closes.
func enterJob(id string) error {
	h, err := windows.CreateJobObject(nil, jobName(id))
	if err != nil {
		return err
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}
	if _, err := windows.SetInformationJobObject(h, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		windows.CloseHandle(h)
		return err
	}
	self, _ := windows.GetCurrentProcess()
	if err := windows.AssignProcessToJobObject(h, self); err != nil {
		windows.CloseHandle(h)
		return err
	}
	jobHandle = h
	return nil
}

// killTree terminates the unit's job. If the job cannot be opened it falls back to
// killing the helper and every descendant it can still find.
func killTree(u *Unit) error {
	descendants := collectTree(u.ShimPID)
	r, _, _ := procOpenJobObject.Call(jobObjectTerminate, 0, uintptr(unsafe.Pointer(jobName(u.ID))))
	if h := windows.Handle(r); h != 0 {
		_ = windows.TerminateJobObject(h, 1)
		windows.CloseHandle(h)
	} else if p, err := os.FindProcess(u.ShimPID); err == nil {
		_ = p.Kill()
	}
	waitGone(u, 5*time.Second)
	for _, d := range descendants {
		// Only kill what is provably the same process (pid + start time), never a reused pid.
		if procinfo.Alive(int(d.pid), d.start) {
			if p, err := process.NewProcess(d.pid); err == nil {
				_ = p.Kill()
			}
		}
	}
	return nil
}

type procRef struct {
	pid   int32
	start int64
}

func collectTree(pid int) []procRef {
	var out []procRef
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return nil
	}
	var walk func(*process.Process, int)
	walk = func(p *process.Process, depth int) {
		if depth > 20 {
			return
		}
		kids, _ := p.Children()
		for _, k := range kids {
			if t, err := k.CreateTime(); err == nil {
				out = append(out, procRef{k.Pid, t})
			}
			walk(k, depth+1)
		}
	}
	walk(p, 0)
	return out
}
