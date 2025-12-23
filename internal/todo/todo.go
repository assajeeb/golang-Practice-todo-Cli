package todo

import (
	"time"
)

type Todo struct {
	Id           int       `csv:"id"`
	Title        string    `csv:"title"`
	Description  string    `csv:"description"`
	Status       bool      `csv:"status"`
	DueTime      time.Time `csv:"due"`
	CreatedTime  time.Time `csv:"create_at"`
	ModifiedTime time.Time `csv:"modified_at"`
}

func New(titile, description string) *Todo {
	return &Todo{
		Title:        titile,
		Description:  description,
		Status:       false,
		CreatedTime:  time.Now(),
		ModifiedTime: time.Now(),
	}
}

func (todo *Todo) Save() error {

	return WriteCsvFile(todo)

}
