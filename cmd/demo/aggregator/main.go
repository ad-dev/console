package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ad-dev/console"
	"github.com/ad-dev/console/table"
	"github.com/ad-dev/console/table/aggregator"
	"github.com/ad-dev/console/textstyle"
)

func main() {
	var maxColumnWidth uint = 20
	t := table.New(maxColumnWidth, false, os.Stdout)
	t.AddHeader([]string{"h1", "h2"})
	t.SetTruncateAllCells(true)
	t.AddAnyRow([]any{11, 15})
	t.AddAnyRow([]any{14, 18})
	t.AddAnyRow([]any{05, 56})
	t.AddAnyRow([]any{05, aggregator.SumVertcally().SetPrecision(3)})
	t.AddAnyRow([]any{0.51, 1, aggregator.SumHorizontally().SetPrecision(2)})
	t.AddAnyRow([]any{0.5, 28, 1, aggregator.SumHorizontally().SetPrecision(1)})
	t.AddAnyRow([]any{aggregator.AvgVertcally().SetPrecision(3)})
	t.AddAnyRow([]any{aggregator.MinVertcally().SetPrecision(3)})
	t.AddAnyRow([]any{aggregator.MaxVertcally().SetPrecision(3)})
	t.AddAnyRow([]any{"mmmmmmmmmmmmmmmmmmmmmmmmmmm"})
	t.AddAnyRow([]any{"5", "2"})
	t.AddAnyRow([]any{"mmmmmmmmmmmm", "3", "h", "123"})
	t.AddAnyRow([]any{"mxm!"})
	t.AddAnyRow([]any{"m🧅😀🧅世界😼m!"})
	t.AddAnyRow([]any{"mmmmm🐕🦓"})
	t.AddAnyRow(
		[]any{
			"m🧅✔👨‍👩‍👧‍👦✔️✔m!",
			textstyle.NewTextInStyle("RED", textstyle.ColorForegroundRed).String() + "\n" +
				textstyle.NewTextInStyle("GREEN", textstyle.ColorForegroundGreen).String() + "\n" +
				textstyle.NewTextInStyle("BLUE", textstyle.ColorForegroundBlue).String() + "\n" +
				textstyle.NewTextInStyle("✔"+string(console.EmojiVariationSelector)+"\u00A0!", textstyle.ColorForegroundBlue).String() + "\n",
			textstyle.NewTextInStyle(textstyle.NewHyperlink("http://xad.lt/", "LINK🧅✔️!").String(), textstyle.ColorForegroundOrange).String(),
		},
	)
	t.AddAnyRow([]any{"界😼👨‍👩‍👧‍👦☺️🟃🟟e\u0301"})
	t.AddAnyRow([]any{"✔" + string(console.EmojiVariationSelector) + "\u00A0!"})
	t.AddAnyRow([]any{textstyle.NewHyperlink("http://tekstai.xad.lt/", "Tekstai m🧅✔️!")})
	t.AddAnyRow([]any{"界\n😼\n👨‍👩‍👧‍👦☺️\n🟃🟟e\n\u0301"})
	t.SetCellFormatter(
		0,
		0,
		func(tc console.TableCell) string {
			str := tc.Value().(string)

			str += "! @" + strconv.Itoa(tc.Row()) + ", " + strconv.Itoa(tc.Column())

			return str
		},
		table.NewCellCondition(0, 0, table.Equals, "11"),
	)
	t.SetTheme(table.Smooth)
	fmt.Println(t.ThemeName())

	t.AddBorderInbetweenRowsIf(
		table.NewCell(table.AnyIndex, 0, table.ValueChange{V0: "5"}), // border when value changes from 5 to any
		table.NewCell(table.AnyIndex, 1, table.ValueChange{}),        //AND any value change
		table.NewCell(table.AnyIndex, 2, table.ValueChange{}),        //AND any value change
		table.NewCell(table.AnyIndex, 3, table.ValueChange{}),        //AND any value change
	)

	mcwStr := fmt.Sprint(maxColumnWidth)
	l := len(mcwStr)
	fmt.Printf(
		" <%s>\n",
		strings.Repeat("-", int(maxColumnWidth)/2-l-1)+" "+mcwStr+" "+strings.Repeat("-", int(maxColumnWidth)/2-l-1),
	)
	t.Display()
}
