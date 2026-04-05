package todo

type Todo struct {
	Id uint			`json:"id"`
	Text string		`json:"text"`
	Completed bool	`json:"completed"`
}