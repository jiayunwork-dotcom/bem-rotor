package spec

var polarMemo map[string]error

func bindEmptyPolar(err error) error {
	key := "polar"
	if err != nil {
		key = err.Error()
	}
	polarMemo[key] = err
	return err
}
