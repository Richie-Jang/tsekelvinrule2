package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/samber/lo"
)

func makeTimeStampString(lesSize int64) string {
	t := time.Now().Format("15.04.05,01.02.2006")
	return fmt.Sprintf(":TIMESTAMP %s,%d", t, lesSize)
}

/*
mode: 1 (Long) 2(XL) 3(XXL) 4(XXXL)
*/
func SaveFWListFile(net_pad_map map[int][]*Pad, fwlistfile string, lesfile string, mode int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic occurred: %v", r)
		}
	}()

	lesName := strings.Split(filepath.Base(lesfile), ".")[0]

	f1, _ := os.Stat(lesfile)
	lesSize := f1.Size()

	timeCode := makeTimeStampString(lesSize)

	f := lo.Must(os.Create(fwlistfile))
	defer f.Close()

	bw := bufio.NewWriter(f)

	defer func() {
		bw.Flush()
	}()

	fmt.Fprintf(bw, "#NAME:%s\r\n", lesName)
	fmt.Fprintf(bw, "%s\r\n", timeCode)
	bw.WriteString("  #FOURWIRE\r\n")
	bw.WriteString("  %\r\n")

	// loop
	nets := lo.Keys(net_pad_map)
	sort.Ints(nets)
	for _, net := range nets {
		pads := net_pad_map[net]
		if len(pads) <= 1 {
			continue
		}
		pp := pads[0]
		for _, p := range pads[1:] {
			p1, p2 := pp.PadId, p.PadId
			if p1 > p2 {
				p1, p2 = p2, p1
			}
			fmt.Fprintf(bw, "    @ I%d I%d 1e+04 0 100 Z%d\r\n", p1, p2, mode)
		}
	}

	bw.WriteString("  !\r\n")
	bw.WriteString("!\r\n")
	return
}
