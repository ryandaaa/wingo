//go:build windows && !amd64

package native

type d2dPresenter struct{}

func (*d2dPresenter) close()                                       {}
func (*d2dPresenter) present(uintptr, int, int, []byte, bool) bool { return false }
