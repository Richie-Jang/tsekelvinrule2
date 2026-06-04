package main

import "fmt"

func main() {

	lesfile := `D:\Boards\L0\L0.les`

	lesMap, err := loadLesFile(lesfile)
	if err != nil {
		panic(err)
	}

	primaryPadMap := CollectPrimaryPad(lesMap)
	fmt.Println(primaryPadMap)
}
