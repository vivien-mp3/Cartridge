package shortcuts

import "log"

func CheckError(err error, mess string) bool {
	if err != nil {
		log.Printf("%s : %v" ,mess, err)
		return true
	}
	return false
}