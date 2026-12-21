package service

type RevisionError struct {
	Current int
	Next    int
}

func (e *RevisionError) Error() string {
	return "invlaid revision"
}
