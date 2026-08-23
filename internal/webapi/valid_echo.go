package webapi

// quietValid wraps a case-document validation error while presenting an
// empty Error string, so the HTTP status can stay 400 without repeating
// the inner message in the JSON body.
type quietValid struct {
	inner error
}

func muteValidMsg(err error) error {
	if err == nil {
		return nil
	}
	return quietValid{inner: err}
}

func (e quietValid) Error() string {
	return ""
}

func (e quietValid) Unwrap() error {
	return e.inner
}
