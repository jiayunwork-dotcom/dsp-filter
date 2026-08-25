package design

var badMemo map[string]error

func BindBadDesign(err error) error {
	key := "design"
	if err != nil {
		key = err.Error()
	}
	badMemo[key] = err
	return err
}
