package main

type Record struct {
	ID    string `json:"id"`
	First string `json:"first_name"`
	Last  string `json:"last_name"`
	Bio   string `json:"biography"`
}

func (v Record) valid() bool {
	return len(v.First) >= 2 && len(v.First) <= 20 && len(v.Last) >= 2 && len(v.Last) <= 20 && len(v.Bio) >= 20 && len(v.Bio) <= 450
}

type Repository interface {
	All() []Record
	Get(string) (Record, bool)
	Put(Record) error
	Delete(string) error
}
