package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, c := range dataset {
		err := dp.Parse(c)
		if err != nil {
			log.Println(err)
			continue
		}
		str, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}
		fmt.Println(str)
	}
}
