package actioninfo

import "log"

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {

		err := dp.Parse(data)
		if err != nil {
			log.Println(err)
			continue
		}

		_, err = dp.ActionInfo()
		if err != nil {
			log.Println(err)
		}
	}
}
