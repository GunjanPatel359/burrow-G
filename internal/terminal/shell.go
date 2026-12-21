package terminal

// WithPath wraps argv so it runs with PATH set to path, for terminals that
// start tabs with their own PATH. sh is found with lookPath, not a fixed
// /bin/sh, so systems without a shell there (Nix, restricted sandboxes) work.
// Without path or sh, argv runs unchanged.
func WithPath(lookPath func(string) (string, error), path string, argv []string) []string {
	if path == "" || lookPath == nil {
		return argv
	}
	sh, err := lookPath("sh")
	if err != nil || sh == "" {
		return argv
	}
	return append([]string{sh, "-c", `PATH=$1; export PATH; shift; exec "$@"`, "sh", path}, argv...)
}
