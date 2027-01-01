package button

type Operation string

const (
	OperationOpenURL   Operation = "OpenURL"
	OperationStartGame Operation = "StartGame"
)

func (o Operation) String() string {
	return string(o)
}
