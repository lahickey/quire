package kit

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	lgtable "charm.land/lipgloss/v2/table"
	"github.com/charmbracelet/x/term"
)

var (
	Bold = lipgloss.NewStyle().Bold(true)
	Dim  = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	Good = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	Warn = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	Bad  = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))

	// said says Say has printed, so a heading after it is set apart.
	said bool
)

// Report is how a tool's tables show: the columns of numbers, by header,
// aligned right, and the words for how something stands, in their colours.
type Report struct {
	Numeric map[string]bool
	Status  map[string]lipgloss.Style
}

// Say prints a line as Println does, its colours as stdout takes them: none
// when it is not a terminal.
func Say(a ...any) {
	said = true
	_, _ = lipgloss.Println(a...)
}

// Heading prints a section's title in bold, then whatever follows it on its
// line, with a blank line before it when something was printed already.
func Heading(title string, rest ...any) {
	if said {
		Say()
	}
	Say(append([]any{Bold.Render(title)}, rest...)...)
}

// Verdict is a line saying how something ended: a tick, or a cross when it
// failed, then its words.
func Verdict(ok bool, words ...string) string {
	mark := Bad.Render("✗")
	if ok {
		mark = Good.Render("✓")
	}
	return mark + " " + strings.Join(words, "  ")
}

// Confirm puts a question to the person and says whether they answered yes.
func Confirm(question string) bool {
	fmt.Print(question + " [y/N] ")
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	a := strings.ToLower(strings.TrimSpace(answer))
	return a == "y" || a == "yes"
}

// Width is the terminal's width in columns, or 0 when stdout is not one.
func Width() int {
	w, _, err := term.GetSize(os.Stdout.Fd())
	if err != nil {
		return 0
	}
	return w
}

// Table prints rows under a dim header and rule, indented, with status words
// in their colours and numbers to the right. To fit the terminal the widest
// column gives way, then the widest of what is left.
func (r Report) Table(header []string, rows [][]string) {
	widths, total := make([]int, len(header)), 0
	for _, row := range append([][]string{header}, rows...) {
		for i, c := range row {
			widths[i] = max(widths[i], lipgloss.Width(c)+2)
		}
	}
	for _, w := range widths {
		total += w
	}
	for room := Width() - 2; room > 0 && total > room && slices.Max(widths) > 3; total-- {
		widths[slices.Index(widths, slices.Max(widths))]--
	}
	t := lgtable.New().Headers(header...).Rows(rows...).Wrap(false).
		BorderTop(false).BorderBottom(false).BorderLeft(false).BorderRight(false).BorderColumn(false).BorderStyle(Dim).
		StyleFunc(func(row, col int) lipgloss.Style {
			s := lipgloss.NewStyle().PaddingRight(2).Width(widths[col])
			if r.Numeric[header[col]] {
				s = s.AlignHorizontal(lipgloss.Right)
			}
			if row == lgtable.HeaderRow {
				return s.Inherit(Dim)
			}
			c := rows[row][col]
			st, ok := r.Status[c]
			if !ok {
				first, _, _ := strings.Cut(c, " ")
				st = r.Status[first]
			}
			return s.Inherit(st)
		})
	for line := range strings.Lines(t.String()) {
		Say("  " + strings.TrimRight(line, " \n"))
	}
}
