package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/samber/lo"
)

type Pad struct {
	Net   int
	PadId int
	X     float64
	Y     float64
	Side  int // 1: top, 2: bot
}

/**
 * @param lesFile
 * @return map[net, pads]
 */
func loadLesFile(lesFile string) (res map[int][]*Pad, err error) {
	// mm
	var (
		divider   = 100.0
		isheader  = true
		is_metric = true
		net_reg   = regexp.MustCompile(`@(\d+)`)
		pad_reg   = regexp.MustCompile(`I(\d+)X([\d\-]+)Y([\d\-]+)A.+V(\d+)?`)
		cur_net   = 0
	)

	defer func() {
		if r := recover(); r != nil {
			if res != nil {
				clear(res)
			}
			res = nil
			err = fmt.Errorf("%v", r)
		}
	}()

	f := lo.Must(os.Open(lesFile))
	defer f.Close()

	br := bufio.NewScanner(f)

	res = make(map[int][]*Pad)

	for br.Scan() {
		t := br.Text()
		if t == "" {
			continue
		}

		if strings.HasPrefix(t, "UNIT:") {
			v := strings.Split(t, ":")
			if v[1] == "INCH" {
				is_metric = false
			}

			if len(v) >= 3 {
				divider = lo.Must(strconv.ParseFloat(v[2], 64))
				if !is_metric {
					divider = divider / 25.4
				}
			}
			continue
		}

		if t[0] == '%' {
			isheader = false
			continue
		}

		if isheader {
			continue
		}

		// parse net
		if t[0] == '@' {
			if t[1] == '!' {
				continue
			}
			fs := net_reg.FindStringSubmatch(t)
			if len(fs) == 0 {
				clear(res)
				res = nil
				return nil, fmt.Errorf("parse net error: %s", t)
			}
			cur_net = lo.Must(strconv.Atoi(fs[1]))
			continue
		}

		// pad parse
		fs := pad_reg.FindStringSubmatch(t)
		if len(fs) == 0 {
			clear(res)
			res = nil
			return nil, fmt.Errorf("parse pad error: %s", t)
		}

		padId := lo.Must(strconv.Atoi(fs[1]))
		x := lo.Must(strconv.ParseFloat(fs[2], 64))
		y := lo.Must(strconv.ParseFloat(fs[3], 64))
		side := 1
		if fs[4] != "" {
			side = lo.Must(strconv.Atoi(fs[4]))
		}
		x = x / divider
		y = y / divider
		if side != 1 {
			side = 2
		}

		if _, ok := res[cur_net]; !ok {
			res[cur_net] = make([]*Pad, 0)
		}
		res[cur_net] = append(res[cur_net], &Pad{
			Net:   cur_net,
			PadId: padId,
			X:     x,
			Y:     y,
			Side:  side,
		})
	}

	if err = br.Err(); err != nil {
		clear(res)
		res = nil
	}
	return
}

/*
Single Side Pads -> Search Left Corner Pad
*/
func SearchLeftCornerPad(pads []*Pad) *Pad {

	if len(pads) == 1 {
		return pads[0]
	}

	// clone
	new_pads := slices.Clone(pads)

	// sort
	sort.SliceStable(new_pads, func(i, j int) bool {
		p1 := new_pads[i]
		p2 := new_pads[j]
		return p1.Y < p2.Y
	})

	sort.SliceStable(new_pads, func(i, j int) bool {
		p1 := new_pads[i]
		p2 := new_pads[j]
		return p1.X < p2.X
	})

	res := new_pads[0]

	clear(new_pads)
	new_pads = nil

	return res
}

/*
after loadlesfile and get map[net, primarypad]
*/
func CollectPrimaryPad(net_pad_map map[int][]*Pad) map[int]Pad {
	res := make(map[int]Pad)
	for net, pads := range net_pad_map {

		top_side_pads := make([]*Pad, 0)
		bot_side_pads := make([]*Pad, 0)
		for _, pad := range pads {
			if pad.Side == 1 {
				top_side_pads = append(top_side_pads, pad)
			} else {
				bot_side_pads = append(bot_side_pads, pad)
			}
		}

		if net == 4 {
			fmt.Println("break")
		}

		// small count pad side -> primary chance
		if len(top_side_pads) == 0 {
			res[net] = *SearchLeftCornerPad(bot_side_pads)
			continue
		}

		if len(bot_side_pads) == 0 {
			res[net] = *SearchLeftCornerPad(top_side_pads)
			continue
		}

		if len(top_side_pads) >= len(bot_side_pads) {
			res[net] = *SearchLeftCornerPad(bot_side_pads)
		} else {
			res[net] = *SearchLeftCornerPad(top_side_pads)
		}
	}
	return res
}
