package ui

type Model struct {
	counter int
}

func NewModel() Model {
	return Model{
		counter: 0,
	}
}
