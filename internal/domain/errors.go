package domain

type ErrKind int

const (
	KindInvalid ErrKind = iota + 1
	KindNotFound
	KindConflict
	KindUnauthenticated
)

type Error struct {
	Kind ErrKind
	Msg  string
	Err  error
}

func (e *Error) Error() string { return e.Msg }
func (e *Error) Unwrap() error { return e.Err }

var (
	ErrInvalidRefresh = &Error{Kind: KindUnauthenticated, Msg: "invalid refresh token"}
	ErrInvalidAccess  = &Error{Kind: KindUnauthenticated, Msg: "invalid access token"}
)
