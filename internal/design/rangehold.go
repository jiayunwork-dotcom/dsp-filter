package design

var rangeMemo map[string]error

func bindRangeMemo(err error) error {
	key := "range"
	if err != nil {
		key = err.Error()
	}
	rangeMemo[key] = err
	return err
}
