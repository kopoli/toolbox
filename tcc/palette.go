package main

import (
	"fmt"
	"strings"
)

type Palette struct {
	Colors []string
}

func (p *Palette) Demo(verbose bool) string {
	sb := &strings.Builder{}
	if verbose {
		for i := range p.Colors {
			fmt.Fprintf(sb, "%s%d%s. %s ", ColorCode(p.Colors[i]), i, ColorCode("reset"), p.Colors[i])
		}
	} else {
		for i := range p.Colors {
			fmt.Fprintf(sb, "%s%d%s ", ColorCode(p.Colors[i]), i, ColorCode("reset"))
		}
	}

	return sb.String()
}

func GetPalette(name string) *Palette {
	if _, ok := Palettes[name]; !ok {
		return &DefaultPalette
	}
	return Palettes[name]
}

var (
	DefaultPalette = Palette{[]string{"red", "green", "yellow", "blue", "purple", "cyan"}}

	Palettes = map[string]*Palette{
		"default": &DefaultPalette,
		"complex": &Palette{
			[]string{"99+u", "black+i:green+i", "red+b", "blue+h", "yellow", "red+h", "yellow+h"},
		},
	}
)

