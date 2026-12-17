package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/ales999/cisaccs/v2"
	"github.com/ales999/ffv/utils"
)

var cli struct {
	CheckHosts   []string `arg:"" name:"hosts" help:"Name of cisco hosts for finded IP"`
	UniqueOutput bool     `help:"Вывод будет один общий" short:"u" default:"false"`
	PortSsh      int      `help:"SSH порт для доступа к cisco" short:"p" default:"22"`
	CisFileName  string   `help:"Путь к файлу конфигурации имя_cisco/группа/ip" default:"/etc/cisco/cis.yaml" env:"CIS2FILE"`
	PwdFileName  string   `help:"Путь к файлу конфигурации имя_группы/имя/пароль" default:"/etc/cisco/passw.json" env:"CIS2PWDS"`
	UsedOutput   bool     `help:"Вывод используемых VLAN" short:"r" default:"false"`
	PrintCount   bool     `help:"Показать общее количество" short:"c" default:"false"`
	ReserveFile  string   `help:"Путь к файлу резервируемых VLAN (по строке: номер или диапазон 'N - M')" short:"f" default:"" env:"FFV_RESERVE"`
}

//var skipVlans []string

func main() {

	ctx := kong.Parse(&cli,
		kong.Name("ffv"),
		kong.Description("Find Free Vlans"),
		kong.UsageOnError(),
	)

	if currentUserUid == "0" {
		fmt.Println("Запрет запуска под root")
		os.Exit(1)
	}

	if cli.UsedOutput {
		err := findUsedVlan(cli.CheckHosts)
		ctx.FatalIfErrorf(err)
	} else {
		err := findFreeVlan(cli.CheckHosts)
		ctx.FatalIfErrorf(err)
	}

}

type hostVlans struct {
	host  string
	vlans []utils.VlanLineData
}

func collectVlans(hosts []string) ([]hostVlans, error) {
	acc := cisaccs.NewCisAccount(cli.CisFileName, cli.PwdFileName)
	cmds := []string{"sh vlan br"}

	var results []hostVlans
	var failed []string

	for _, hst := range hosts {
		cisout, err := acc.OneCisExecuteSsh(hst, cli.PortSsh, cmds)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s\n", err.Error())
			failed = append(failed, hst)
			continue
		}

		hv := hostVlans{host: hst, vlans: []utils.VlanLineData{}}
		for _, line := range cisout {
			_nvl := utils.ParseVlan(line)
			if _nvl.GetId() == 0 {
				continue
			}
			hv.vlans = append(hv.vlans, _nvl)
		}
		results = append(results, hv)
	}

	if len(failed) > 0 {
		var ok []string
		for _, hv := range results {
			ok = append(ok, hv.host)
		}
		return results, fmt.Errorf("failed hosts: %s; processed hosts (data printed): %s",
			strings.Join(failed, ", "), strings.Join(ok, ", "))
	}
	return results, nil
}

func loadReserved() ([]utils.VlanLineData, error) {
	if cli.ReserveFile == "" {
		return nil, nil
	}
	return loadReservedVlans(cli.ReserveFile, os.Stderr)
}

func findUsedVlan(hosts []string) error {
	reserved, rerr := loadReserved()
	if rerr != nil {
		return rerr
	}

	hvs, err := collectVlans(hosts)

	var allVlans []utils.VlanLineData
	for _, hv := range hvs {
		allVlans = append(allVlans, hv.vlans...)
	}

	if !cli.UniqueOutput {
		if len(hvs) == 1 {
			for _, v := range hvs[0].vlans {
				v.PrintData()
			}
		} else {
			for _, hv := range hvs {
				fmt.Println("----------")
				fmt.Println(hv.host, ":")
				for _, v := range hv.vlans {
					v.PrintData()
				}
			}
		}
		if len(reserved) > 0 {
			fmt.Println("----------")
			fmt.Println("резерв:")
			for _, v := range reserved {
				v.PrintData()
			}
		}
	} else {
		allVlans = append(allVlans, reserved...)
		if len(allVlans) > 0 {
			printUniqueVlans(allVlans)
		}
	}

	if cli.PrintCount {
		var usedCount int
		var totalLabel string
		if cli.UniqueOutput {
			usedCount = countUnique(allVlans)
			totalLabel = "Всего уникальное количество используемых"
		} else {
			usedCount = len(allVlans) + len(reserved)
			totalLabel = "Всего количество используемых"
		}
		fmt.Printf("%s = %d\n", totalLabel, usedCount)
	}

	return err
}

func sortVlanSlice(vlans []utils.VlanLineData) {
	sort.Slice(vlans, func(i, j int) bool {
		return vlans[i].GetId() < vlans[j].GetId()
	})
}

func printUniqueVlans(vlans []utils.VlanLineData) {
	sortVlanSlice(vlans)
	var seen = make(map[int]bool)
	for _, v := range vlans {
		id := v.GetId()
		if !seen[id] {
			seen[id] = true
			fmt.Printf("ID %d, Name: %s\n", id, v.GetName())
		}
	}
}

func countUnique(vlans []utils.VlanLineData) int {
	var seen = make(map[int]bool)
	for _, v := range vlans {
		seen[v.GetId()] = true
	}
	return len(seen)
}

func countFree(fr []FreeRange) int {
	var n int
	for _, f := range fr {
		n += f.stop - f.start + 1
	}
	return n
}

func findFreeVlan(hosts []string) error {
	reserved, rerr := loadReserved()
	if rerr != nil {
		return rerr
	}

	hvs, err := collectVlans(hosts)

	var freeCount int

	if !cli.UniqueOutput {
		if len(hvs) == 1 {
			fr := GenerateRange(append(append([]utils.VlanLineData{}, hvs[0].vlans...), reserved...), false)
			PrintFreeRange(fr)
			freeCount += countFree(fr)
		} else {
			for _, hv := range hvs {
				fr := GenerateRange(append(append([]utils.VlanLineData{}, hv.vlans...), reserved...), false)
				fmt.Println("----------")
				fmt.Println(hv.host, ":")
				PrintFreeRange(fr)
				freeCount += countFree(fr)
			}
		}
	} else {
		var allVlans []utils.VlanLineData
		for _, hv := range hvs {
			allVlans = append(allVlans, hv.vlans...)
		}
		allVlans = append(allVlans, reserved...)
		if len(hvs) > 0 || len(reserved) > 0 {
			fr := GenerateRange(allVlans, true)
			PrintFreeRange(fr)
			freeCount += countFree(fr)
		}
	}

	if cli.PrintCount {
		var totalLabel string
		if cli.UniqueOutput {
			totalLabel = "Всего уникальное количество свободных"
		} else {
			totalLabel = "Всего количество свободных"
		}
		fmt.Printf("%s = %d\n", totalLabel, freeCount)
	}

	return err
}

// Печать результатов
func PrintFreeRange(freerange []FreeRange) {

	for _, v := range freerange {
		v.PrintData()
	}

}

const lastVLANID = 4094

var reservedVLANIDs = []int{1, 1002, 1003, 1004, 1005}

func GenerateRange(vlans []utils.VlanLineData, unique bool) []FreeRange {

	var zanvls []int
	var fouts []FreeRange

	for _, vl := range vlans {
		zanvls = append(zanvls, vl.GetId())
	}

	zanvls = append(zanvls, reservedVLANIDs...)

	sort.Ints(zanvls)
	if unique {
		zanvls = RemoveDuplicateInt(zanvls)
	}

	if zanvls[0] > 1 {
		fouts = append(fouts, *NewFreeRange(1, zanvls[0]-1))
	}

	for i, used := range zanvls {
		next := lastVLANID + 1
		if i+1 < len(zanvls) {
			next = zanvls[i+1]
		}
		if used+1 < next {
			fouts = append(fouts, *NewFreeRange(used+1, next-1))
		}
	}

	return fouts

}
