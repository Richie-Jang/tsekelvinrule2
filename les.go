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

var (
	lesDivider = 100.0 // include inch * 25.4
	Divider    = 100.0 //  only digits
)

type Pad struct {
	Net        int
	PadId      int
	X          float64
	Y          float64
	Side       int // 1: top, 2: bot
	IsTestable bool
	Info       string // AST1
}

func (p *Pad) String() string {
	xint := int(p.X * Divider)
	yint := int(p.Y * Divider)

	return fmt.Sprintf("I%dX%dY%d%sV%d",
		p.PadId, xint, yint, p.Info, p.Side)
}

/*
old atf file converting to les
*/
func loadAtfFile(atffile string) (res map[int][]*Pad, err error) {

	lesDivider = 100.0
	Divider = 100.0

	// mm
	var (
		isheader  = true
		is_metric = true
		net_reg   = regexp.MustCompile(`@(\d+)`)
		pad_reg   = regexp.MustCompile(`I?(\d+)?X([\d\-]+)Y([\d\-]+)(.+)?V(\d+)?`)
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

	f := lo.Must(os.Open(atffile))
	defer f.Close()

	br := bufio.NewScanner(f)

	res = make(map[int][]*Pad)
	preInfoStr := ""

	// inner function
	parsePadLine := func(t string, virtualPadId int) *Pad {
		fs := pad_reg.FindStringSubmatch(t)
		if len(fs) == 0 {
			return nil
		}

		padId := virtualPadId
		if fs[1] != "" {
			padId = lo.Must(strconv.Atoi(fs[1]))

		}
		x := lo.Must(strconv.ParseFloat(fs[2], 64))
		y := lo.Must(strconv.ParseFloat(fs[3], 64))
		side := 1
		if fs[5] != "" {
			side = lo.Must(strconv.Atoi(fs[5]))
		}
		x = x / lesDivider
		y = y / lesDivider
		if side != 1 {
			side = 2
		}

		if _, ok := res[cur_net]; !ok {
			res[cur_net] = make([]*Pad, 0)
		}

		is_testable := !strings.Contains(t, "L")
		if fs[4] != "" {
			preInfoStr = fs[4]
			if !strings.HasPrefix(preInfoStr, "AS") {
				preInfoStr = "AS" + preInfoStr
			}
		}
		return &Pad{
			Net:        cur_net,
			PadId:      padId,
			X:          x,
			Y:          y,
			Side:       side,
			IsTestable: is_testable,
			Info:       preInfoStr,
		}
	}

	// virtual padid
	var vpadId = 1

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
				lesDivider = lo.Must(strconv.ParseFloat(v[2], 64))
				Divider = lesDivider
				if !is_metric {
					lesDivider = lesDivider / 25.4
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
				isheader = true
				continue
			}
			fs := net_reg.FindStringSubmatch(t)
			if len(fs) == 0 {
				clear(res)
				res = nil
				return nil, fmt.Errorf("parse net error: %s", t)
			}
			cur_net = lo.Must(strconv.Atoi(fs[1]))

			ppp := parsePadLine(t, vpadId)
			if ppp != nil {
				vpadId++
				res[cur_net] = append(res[cur_net], ppp)
			}
			continue
		}
		// pad parse
		ppp := parsePadLine(t, vpadId)
		if ppp != nil {
			vpadId++
			res[cur_net] = append(res[cur_net], ppp)
		}
	}

	if err = br.Err(); err != nil {
		clear(res)
		res = nil
	}
	return
}

/**
 * @param lesFile
 * @return map[net, pads]
 */
func loadLesFile(lesFile string) (res map[int][]*Pad, err error) {
	lesDivider = 100.0
	Divider = 100.0
	//mm
	var (
		isheader  = true
		is_metric = true
		net_reg   = regexp.MustCompile(`@(\d+)`)
		pad_reg   = regexp.MustCompile(`I(\d+)X([\d\-]+)Y([\d\-]+)(.+)V(\d+)?`)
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
				lesDivider = lo.Must(strconv.ParseFloat(v[2], 64))
				Divider = lesDivider
				if !is_metric {
					lesDivider = lesDivider / 25.4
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
		if fs[5] != "" {
			side = lo.Must(strconv.Atoi(fs[5]))
		}
		x = x / lesDivider
		y = y / lesDivider
		if side != 1 {
			side = 2
		}

		if _, ok := res[cur_net]; !ok {
			res[cur_net] = make([]*Pad, 0)
		}

		is_testable := !strings.Contains(t, "L")
		info_str := fs[4]
		res[cur_net] = append(res[cur_net], &Pad{
			Net:        cur_net,
			PadId:      padId,
			X:          x,
			Y:          y,
			Side:       side,
			IsTestable: is_testable,
			Info:       info_str,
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
func searchLeftCornerPad(pads []*Pad) *Pad {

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

		// small count pad side -> primary chance
		if len(top_side_pads) == 0 {
			res[net] = *searchLeftCornerPad(bot_side_pads)
			continue
		}

		if len(bot_side_pads) == 0 {
			res[net] = *searchLeftCornerPad(top_side_pads)
			continue
		}

		if len(top_side_pads) >= len(bot_side_pads) {
			res[net] = *searchLeftCornerPad(bot_side_pads)
		} else {
			res[net] = *searchLeftCornerPad(top_side_pads)
		}
	}
	return res
}

func sortXYPads(pads []*Pad) {
	sort.SliceStable(pads, func(i, j int) bool {
		p1 := pads[i]
		p2 := pads[j]
		return p1.Y < p2.Y
	})

	sort.SliceStable(pads, func(i, j int) bool {
		p1 := pads[i]
		p2 := pads[j]
		return p1.X < p2.X
	})
}

/*
searched primary pad in single side pads, this pads contain testable , middle
already sorted
*/
func searchPrimaryPadInSingleSidePads(pads []*Pad) *Pad {
	for _, p := range pads {
		if p.IsTestable {
			return p
		}
	}
	return nil
}

func sortPadsWithPrimaryPad(ppad *Pad, tops, bots []*Pad, isPrimaryTop bool) []*Pad {
	res := make([]*Pad, 0)
	if isPrimaryTop {
		res = append(res, ppad)
		if len(bots) > 0 {
			res = append(res, bots...)
		}
		for _, p := range tops {
			if ppad.PadId != p.PadId {
				res = append(res, p)
			}
		}
	} else {
		res = append(res, ppad)
		if len(tops) > 0 {
			res = append(res, tops...)
		}
		for _, p := range bots {
			if ppad.PadId != p.PadId {
				res = append(res, p)
			}
		}
	}
	return res
}

/*
 * apply sort padids for creating new les
 */
func DoSortNetPadMapForTSERule(net_pad_map map[int][]*Pad) {
	for net, pads := range net_pad_map {
		// top, bot divide
		tops := make([]*Pad, 0)
		bots := make([]*Pad, 0)

		for _, p := range pads {
			if p.Side == 1 {
				tops = append(tops, p)
			} else {
				bots = append(bots, p)
			}
		}

		if len(tops) > 0 {
			sortXYPads(tops)
		}
		if len(bots) > 0 {
			sortXYPads(bots)
		}

		// only bot
		if len(tops) == 0 {
			pp := searchPrimaryPadInSingleSidePads(bots)
			net_pad_map[net] = sortPadsWithPrimaryPad(pp, nil, bots, false)
		} else if len(bots) == 0 {
			pp := searchPrimaryPadInSingleSidePads(tops)
			net_pad_map[net] = sortPadsWithPrimaryPad(pp, tops, nil, true)
		} else {
			// both side
			// small count check
			tpTops := lo.Filter(tops, func(p *Pad, _ int) bool {
				return p.IsTestable
			})
			tpBots := lo.Filter(bots, func(p *Pad, _ int) bool {
				return p.IsTestable
			})

			if len(tpBots) <= len(tpTops) {
				// bot is primary
				pp := searchPrimaryPadInSingleSidePads(tpBots)
				net_pad_map[net] = sortPadsWithPrimaryPad(pp, tops, bots, false)
			} else {
				// top is primary
				pp := searchPrimaryPadInSingleSidePads(tpTops)
				net_pad_map[net] = sortPadsWithPrimaryPad(pp, tops, bots, true)
			}
		}
		clear(tops)
		clear(bots)
	}
}

func SaveLesFileWithSortedPads(backup_lesfile string, new_lesfile string, net_pad_map map[int][]*Pad) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic occurred: %v", r)
		}
	}()

	f := lo.Must(os.Create(new_lesfile))
	defer f.Close()

	bw := bufio.NewWriter(f)
	defer bw.Flush()

	fr := lo.Must(os.Open(backup_lesfile))
	defer fr.Close()

	// extract headers
	br := bufio.NewScanner(fr)
	for br.Scan() {
		t := br.Text()
		if t == "" {
			continue
		}

		if t[0] == '%' {
			fmt.Fprintf(bw, "%s\r\n", t)
			break
		}
		fmt.Fprintf(bw, "%s\r\n", t)
	}

	if err := br.Err(); err != nil {
		return err
	}

	sort_nets := lo.Keys(net_pad_map)
	sort.Ints(sort_nets)

	// renumbering padid
	padIdCount := 1
	for _, net := range sort_nets {
		pads := net_pad_map[net]
		bw.WriteString(fmt.Sprintf("@%d\r\n", net))
		for _, pad := range pads {
			pad.PadId = padIdCount
			fmt.Fprintf(bw, "%s\r\n", pad.String())
			padIdCount++
		}
	}
	bw.WriteString("@!\r\n")
	return
}
