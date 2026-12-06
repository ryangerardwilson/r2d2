package menu

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ryangerardwilson/r2d2/internal/version"
)

// facts are the versions and the hardware shown under the droid. Each is read once, off the key loop. An empty
// field is a row that is left out.
type facts struct {
	c3po      string
	nebula    string
	tesseract string
	omarchy   string
	updated   string
	hardware  string
}

type factsMsg facts

const factTimeout = 2 * time.Second

// The readers are variables so tests can replace them; Run uses these defaults.
var (
	firstLine = commandFirstLine
	readFile  = os.ReadFile
)

const (
	pacmanLog   = "/var/log/pacman.log"
	sysVendor   = "/sys/devices/virtual/dmi/id/sys_vendor"
	productName = "/sys/devices/virtual/dmi/id/product_name"
	cpuInfo     = "/proc/cpuinfo"
	memInfo     = "/proc/meminfo"
)

func readFacts() tea.Msg { return factsMsg(loadFacts()) }

func loadFacts() facts {
	return facts{
		c3po:      versionOf("c3po", "version"),
		nebula:    versionOf("nebula", "version"),
		tesseract: tesseractVersion(),
		omarchy:   firstLine("omarchy-version"),
		updated:   omarchyUpdated(),
		hardware:  hardware(),
	}
}

// commandFirstLine runs a binary found on PATH and returns the first line it prints, or "" when it is missing,
// fails, or takes longer than factTimeout.
func commandFirstLine(name string, args ...string) string {
	path, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), factTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.WaitDelay = 100 * time.Millisecond
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return firstOf(string(out))
}

func firstOf(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return strings.TrimSpace(line)
}

// versionOf drops the binary's own name when its version line starts with it, as `c3po version` does.
func versionOf(name string, args ...string) string {
	return strings.TrimPrefix(firstLine(name, args...), name+" ")
}

// tesseractVersion leaves out a line that is an error rather than a version.
func tesseractVersion() string {
	line := versionOf("tesseract", "version")
	if strings.Contains(line, "valid shape") || utf8.RuneCountInString(line) > 80 {
		return ""
	}
	return line
}

var omarchyChange = regexp.MustCompile(`^\[(\d{4}-\d{2}-\d{2})T[^\]]*\] \[ALPM\] (?:upgraded|downgraded|installed|reinstalled) omarchy \(([^)]*)\)$`)

// omarchyUpdated is the date and the version of the last omarchy package change in the pacman log.
func omarchyUpdated() string {
	data, err := readFile(pacmanLog)
	if err != nil {
		return ""
	}
	last := ""
	for _, line := range strings.Split(string(data), "\n") {
		if match := omarchyChange.FindStringSubmatch(strings.TrimSpace(line)); match != nil {
			landed := match[2]
			if _, after, ok := strings.Cut(landed, "->"); ok {
				landed = after
			}
			last = match[1] + "  " + strings.TrimSpace(landed)
		}
	}
	return last
}

// hardware is vendor and product, the first CPU model, and the memory in whole gigabytes.
func hardware() string {
	machine := joinPresent(" ", fileText(sysVendor), fileText(productName))
	return joinPresent("  ·  ", machine, cpuModel(), memory())
}

func joinPresent(sep string, parts ...string) string {
	var present []string
	for _, part := range parts {
		if part != "" {
			present = append(present, part)
		}
	}
	return strings.Join(present, sep)
}

var marks = strings.NewReplacer("(R)", "", "(TM)", "")

// clean drops trademark marks and runs of spaces.
func clean(s string) string {
	return strings.Join(strings.Fields(marks.Replace(s)), " ")
}

func fileText(path string) string {
	data, err := readFile(path)
	if err != nil {
		return ""
	}
	return clean(string(data))
}

// fileField is the value after the colon on the first line of path whose key is key.
func fileField(path, key string) string {
	data, err := readFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		name, value, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(name) == key {
			return clean(value)
		}
	}
	return ""
}

func cpuModel() string { return fileField(cpuInfo, "model name") }

func memory() string {
	fields := strings.Fields(fileField(memInfo, "MemTotal"))
	if len(fields) == 0 {
		return ""
	}
	kib, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d GB", int(math.Round(kib/1024/1024)))
}

// rows are the version and hardware lines, label then value. r2d2 is read in process, so it is there from the
// first frame; the others wait for the facts.
func (f facts) rows() []string {
	pairs := [][2]string{
		{"r2d2", version.String()},
		{"c3po", f.c3po},
		{"nebula", f.nebula},
		{"tesseract", f.tesseract},
		{"omarchy", f.omarchy},
		{"updated", f.updated},
		{"hardware", f.hardware},
	}
	var rows []string
	for _, pair := range pairs {
		if pair[1] != "" {
			rows = append(rows, fmt.Sprintf("%-11s%s", pair[0], pair[1]))
		}
	}
	return rows
}

// versionLines paints the rows dim and centers them as one block.
func versionLines(f facts, width int) []string {
	rows := f.rows()
	widest := 0
	for _, row := range rows {
		widest = max(widest, utf8.RuneCountInString(row))
	}
	indent := pad(width, widest)
	lines := make([]string, len(rows))
	for i, row := range rows {
		lines[i] = indent + styleMuted + row + styleReset
	}
	return lines
}
