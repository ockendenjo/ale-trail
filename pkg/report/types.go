package report

import (
	"errors"
	"time"
)

type FileWithETag struct {
	File *File
	ETag *string
}

type File struct {
	Reports []*Record `json:"reports"`
}

type Record struct {
	Name       string `json:"name"`
	DateTime   string `json:"dateTime"`
	BeerLeft   bool   `json:"beerLeft"`
	SoftLeft   bool   `json:"softLeft"`
	CiderLeft  bool   `json:"ciderLeft"`
	OtherLeft  bool   `json:"otherLeft"`
	SnacksLeft bool   `json:"snacksLeft"`
}

func (r *Record) Validate() error {
	if len(r.Name) < 1 {
		return errors.New("name is required")
	}
	if _, err := time.Parse(time.RFC3339, r.DateTime); err != nil {
		return errors.New("invalid ")
	}
	return nil
}
