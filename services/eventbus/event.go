package eventbus

type Event struct {
	Type string
	Data interface{}
}