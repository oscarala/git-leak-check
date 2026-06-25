package output

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/oscarala/git-leak-check/internal/classify"
	"github.com/oscarala/git-leak-check/internal/github"
)

var (
	bold    = color.New(color.Bold)
	green   = color.New(color.FgGreen, color.Bold)
	yellow  = color.New(color.FgYellow, color.Bold)
	red     = color.New(color.FgRed, color.Bold)
	cyan    = color.New(color.FgCyan)
	faint   = color.New(color.Faint)
	magenta = color.New(color.FgMagenta, color.Bold)
)

// PrintBanner prints the tool header.
func PrintBanner(username string) {
	fmt.Println()
	magenta.Printf("  git-leak-check")
	fmt.Printf("  —  scanning ")
	bold.Printf("@%s\n", username)
	faint.Println("  checking commit history for exposed e-mail and IP addresses")
}

// PrintProgress prints a single-line progress update (overwrites previous line).
func PrintProgress(repo string, done, total int) {
	pct := 100 * done / total
	bar := progressBar(pct, 20)
	fmt.Printf("\r  %s  %3d%%  %-40s", bar, pct, truncate(repo, 40))
}

// PrintResults renders the full result table and summary.
func PrintResults(w io.Writer, result *github.ScanResult) {
	if w == nil {
		w = os.Stdout
	}

	fmt.Println()
	fmt.Println()

	records := sortedRecords(result.Records)

	if len(records) == 0 {
		faint.Fprintln(w, "  No commits found.")
		return
	}

	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Email", "Name(s)", "Class", "Commits", "First seen in"})
	table.SetBorder(false)
	table.SetColumnSeparator("  ")
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
	)

	var warnings int

	for _, rec := range records {
		cl := classify.Classify(rec.Email)
		if cl == classify.Warning {
			warnings++
		}

		table.Append([]string{
			colorEmail(rec.Email, cl),
			truncate(strings.Join(rec.Names, ", "), 28),
			colorClass(cl),
			fmt.Sprintf("%d", rec.CommitCount),
			repoShort(rec.FirstSeen.Repo),
		})
	}

	table.Render()

	// Summary line.
	fmt.Println()
	total := len(records)
	safe := 0
	for _, rec := range records {
		if classify.Classify(rec.Email) == classify.Safe {
			safe++
		}
	}

	bold.Fprintf(w, "  %d", total)
	fmt.Fprintf(w, " unique address(es) found —  ")
	if warnings > 0 {
		red.Fprintf(w, "%d potential leak(s)", warnings)
	} else {
		green.Fprintf(w, "no private addresses detected")
	}
	fmt.Fprintf(w, "  ·  ")
	faint.Fprintf(w, "%d safe (noreply)\n", safe)

	if warnings > 0 {
		printFixHint(w)
	}

	printIPResults(w, result)
}

// printIPResults renders the table of IP addresses found in commit messages.
func printIPResults(w io.Writer, result *github.ScanResult) {
	ips := sortedIPRecords(result.IPs)
	if len(ips) == 0 {
		return
	}

	fmt.Fprintln(w)
	bold.Fprintln(w, "  IP addresses found in commit messages")
	fmt.Fprintln(w)

	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"IP Address", "Class", "Commits", "First seen in"})
	table.SetBorder(false)
	table.SetColumnSeparator("  ")
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
	)

	var public int
	for _, rec := range ips {
		cl := classify.ClassifyIP(rec.IP)
		if cl == classify.IPPublic {
			public++
		}
		table.Append([]string{
			colorIP(rec.IP, cl),
			colorIPClass(cl),
			fmt.Sprintf("%d", rec.CommitCount),
			repoShort(rec.FirstSeen.Repo),
		})
	}
	table.Render()

	fmt.Fprintln(w)
	bold.Fprintf(w, "  %d", len(ips))
	fmt.Fprintf(w, " unique IP address(es) found —  ")
	if public > 0 {
		red.Fprintf(w, "%d public", public)
	} else {
		green.Fprintf(w, "no public addresses")
	}
	fmt.Fprintf(w, "  ·  ")
	faint.Fprintf(w, "%d private/reserved\n", len(ips)-public)
}

func printFixHint(w io.Writer) {
	fmt.Fprintln(w)
	yellow.Fprintln(w, "  ╔══════════════════════════════════════════════════════════════╗")
	yellow.Fprintln(w, "  ║  How to stop leaking your e-mail address going forward       ║")
	yellow.Fprintln(w, "  ╠══════════════════════════════════════════════════════════════╣")
	yellow.Fprint(w, "  ║  ")
	fmt.Fprint(w, "1. Use your GitHub noreply address globally:              ")
	yellow.Fprintln(w, "  ║")
	yellow.Fprint(w, "  ║  ")
	cyan.Fprint(w, "     git config --global user.email \"<id>+<user>@users.noreply.github.com\"")
	yellow.Fprintln(w, " ║")
	yellow.Fprint(w, "  ║  ")
	fmt.Fprint(w, "     (find your ID at github.com/settings/emails)        ")
	yellow.Fprintln(w, "  ║")
	yellow.Fprint(w, "  ║  ")
	fmt.Fprint(w, "2. Rewrite history (needs git-filter-repo):               ")
	yellow.Fprintln(w, "  ║")
	yellow.Fprint(w, "  ║  ")
	cyan.Fprint(w, "     pip install git-filter-repo")
	yellow.Fprintln(w, "                               ║")
	yellow.Fprint(w, "  ║  ")
	cyan.Fprint(w, "     git filter-repo --email-callback \\")
	yellow.Fprintln(w, "                       ║")
	yellow.Fprint(w, "  ║  ")
	cyan.Fprint(w, "       'return b\"new@users.noreply.github.com\"'")
	yellow.Fprintln(w, "            ║")
	yellow.Fprint(w, "  ║  ")
	fmt.Fprint(w, "3. Enable \"Block pushes that expose my email\" in:        ")
	yellow.Fprintln(w, "  ║")
	yellow.Fprint(w, "  ║  ")
	cyan.Fprint(w, "     github.com/settings/emails")
	yellow.Fprintln(w, "                                ║")
	yellow.Fprintln(w, "  ╚══════════════════════════════════════════════════════════════╝")
	fmt.Fprintln(w)
}

// --- helpers ---

func colorEmail(email string, cl classify.Classification) string {
	switch cl {
	case classify.Safe:
		return green.Sprint(email)
	case classify.Warning:
		return red.Sprint(email)
	default:
		return email
	}
}

func colorClass(cl classify.Classification) string {
	switch cl {
	case classify.Safe:
		return green.Sprint("safe")
	case classify.Warning:
		return red.Sprint("⚠  leaked")
	default:
		return cyan.Sprint("info")
	}
}

func colorIP(ip string, cl classify.IPClassification) string {
	if cl == classify.IPPublic {
		return red.Sprint(ip)
	}
	return ip
}

func colorIPClass(cl classify.IPClassification) string {
	if cl == classify.IPPublic {
		return red.Sprint("⚠  public")
	}
	return cyan.Sprint("private")
}

func repoShort(fullName string) string {
	parts := strings.SplitN(fullName, "/", 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return fullName
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

func progressBar(pct, width int) string {
	filled := pct * width / 100
	bar := "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
	return cyan.Sprint(bar)
}

func sortedRecords(m map[string]*github.EmailRecord) []*github.EmailRecord {
	// Sort: warnings first, then info, then safe; within group by commit count desc.
	order := func(r *github.EmailRecord) int {
		cl := classify.Classify(r.Email)
		switch cl {
		case classify.Warning:
			return 0
		case classify.Info:
			return 1
		default:
			return 2
		}
	}

	out := make([]*github.EmailRecord, 0, len(m))
	for _, r := range m {
		out = append(out, r)
	}

	// Simple insertion sort (N is typically tiny).
	for i := 1; i < len(out); i++ {
		key := out[i]
		j := i - 1
		for j >= 0 && (order(out[j]) > order(key) ||
			(order(out[j]) == order(key) && out[j].CommitCount < key.CommitCount)) {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = key
	}
	return out
}

func sortedIPRecords(m map[string]*github.IPRecord) []*github.IPRecord {
	// Sort: public addresses first, then by commit count desc.
	order := func(r *github.IPRecord) int {
		if classify.ClassifyIP(r.IP) == classify.IPPublic {
			return 0
		}
		return 1
	}

	out := make([]*github.IPRecord, 0, len(m))
	for _, r := range m {
		out = append(out, r)
	}

	for i := 1; i < len(out); i++ {
		key := out[i]
		j := i - 1
		for j >= 0 && (order(out[j]) > order(key) ||
			(order(out[j]) == order(key) && out[j].CommitCount < key.CommitCount)) {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = key
	}
	return out
}

// FormatDate formats a time.Time for display.
func FormatDate(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("2006-01-02")
}
