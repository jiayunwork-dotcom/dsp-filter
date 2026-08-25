package design

var winMemo map[string]error

func bindWinMemo(err error) error {
	key := "window"
	if err != nil {
		key = err.Error()
	}
	winMemo[key] = err
	return err
}
