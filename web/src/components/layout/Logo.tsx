/** The devberth wordmark, in the artwork that suits the current theme. */
export function Logo() {
  return (
    <>
      <img
        src="/brand/devberth-wordmark-light.png"
        alt="devberth"
        className="h-6 w-auto dark:hidden"
      />
      <img
        src="/brand/devberth-wordmark-dark.png"
        alt="devberth"
        className="hidden h-6 w-auto dark:block"
      />
    </>
  );
}
