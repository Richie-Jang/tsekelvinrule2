package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func backUpLesToOriginal(lesfile string) (string, error) {

	parent := filepath.Dir(lesfile)
	fileName := filepath.Base(lesfile)
	originalPath := filepath.Join(parent, "original")

	_, err := os.Stat(originalPath)
	if errors.Is(err, os.ErrNotExist) {
		os.Mkdir(originalPath, 0755)
	}

	backUpFullPath := filepath.Join(originalPath, fileName+".bak")

	_, err = os.Stat(backUpFullPath)
	if errors.Is(err, os.ErrNotExist) {
		// copy file
		data, err := os.ReadFile(lesfile)
		if err != nil {
			panic(err)
		}
		err = os.WriteFile(backUpFullPath, data, 0644)
		if err != nil {
			panic(err)
		}
		fmt.Println("Backup okay")
	}
	return backUpFullPath, nil
}

func main() {

	atffile := `d:\datafolder\tse\kelvinissue\L0\L0.atf`

	jobName := strings.Split(filepath.Base(atffile), ".")[0]
	parent := filepath.Dir(atffile)

	lesfile := filepath.Join(parent, jobName+".les")
	fwlistfile := filepath.Join(parent, jobName+".4wire")

	bk, err := backUpLesToOriginal(atffile)
	if err != nil {
		panic(err)
	}

	lesMap, err := loadAtfFile(bk)
	if err != nil {
		panic(err)
	}

	DoSortNetPadMapForTSERule(lesMap)
	SaveLesFileWithSortedPads(bk, lesfile, lesMap)

	SaveFWListFile(lesMap, fwlistfile, lesfile, 2)
}
