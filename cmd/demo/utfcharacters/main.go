package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/ad-dev/console"
	"github.com/ad-dev/console/table"
	"github.com/ad-dev/console/textstyle"
)

func main() {
	var maxColumnWidth uint = 40
	t := table.New(maxColumnWidth, false, os.Stdout)
	t.AddHeader([]string{"h1", "h2"})
	//t.SetTruncateAllCells(true)

	t.SetTheme(table.Smooth)
	fmt.Println(t.ThemeName())

	t.AddBorderInbetweenRowsIf(
		table.NewCell(table.AnyIndex, 0, table.ValueChange{}),
		table.NewCell(table.AnyIndex, 1, table.ValueChange{}),
		table.NewCell(table.AnyIndex, 2, table.ValueChange{}),
	)

	mcwStr := fmt.Sprint(maxColumnWidth)
	l := len(mcwStr)
	fmt.Printf(
		" <%s>\n",
		strings.Repeat("-", int(maxColumnWidth)/2-l-1)+" "+mcwStr+" "+strings.Repeat("-", int(maxColumnWidth)/2-l-1),
	)
	t.AddRow([]string{"Characters", "Start", "End", "Terminal Column Width"})
	var str string
	var rns []rune
	for _, u := range console.UTFRangesList {
		for _, r := range u.Ranges {
			if len(r.R16) > 0 {
				for _, rr := range r.R16 {
					str = ""
					i := 0
					for c := rr.Lo; c <= rr.Hi; c += rr.Stride {
						str += string(rune(c))
						i++
						if i > int(maxColumnWidth)-2 || c+rr.Stride > rr.Hi {

							rns = []rune(str)
							t.AddAnyRow([]any{str, table.Hex(rns[0]), table.Hex(rns[len(rns)-1]), u.TCWidth})

							str = ""
							i = 0
						}

					}
				}
			}
			str = ""
			if len(r.R32) > 0 {
				for _, rr := range r.R32 {

					str := ""
					i := 0
					for c := rr.Lo; c <= rr.Hi; c += rr.Stride {
						str += string(rune(c))
						i++
						if i > int(maxColumnWidth)-2 || c+rr.Stride > rr.Hi {

							rns = []rune(str)
							t.AddAnyRow([]any{str, table.Hex(rns[0]), table.Hex(rns[len(rns)-1]), u.TCWidth})

							str = ""
							i = 0
						}
					}
				}
			}
		}
	}
	t.AddAnyRow([]any{console.StringWidth(textstyle.NewTextInStyle(string(console.LightCheckMark), textstyle.ColorForegroundDarkGreen).String())})
	t.AddAnyRow(
		[]any{
			textstyle.NewHyperlink(
				"https://github.com/ad-dev/console/blob/master/cmd/demo/utfcharacters/main.go",
				textstyle.FormatString("link to this code on GitHub", textstyle.ColorForegroundRed, textstyle.ColorBackgroundLightGray)+" "+string(console.LightCheckMark),
			),
		},
	)
	t.AddAnyRow([]any{textstyle.NewTextInStyle(string(console.LightCheckMark), textstyle.ColorForegroundDarkGreen)})

	t.Display()
}
