package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/oscarala/git-leak-check/internal/classify"
	"github.com/oscarala/git-leak-check/internal/github"
)

// JSONRecord is the JSON representation of one e-mail address found during scanning.
type JSONRecord struct {
	Email          string         `json:"email"`
	Names          []string       `json:"names"`
	Classification string         `json:"classification"`
	CommitCount    int            `json:"commit_count"`
	FirstSeen      JSONOccurrence `json:"first_seen"`
	LastSeen       JSONOccurrence `json:"last_seen"`
}

// JSONOccurrence holds a single first/last occurrence in JSON output.
type JSONOccurrence struct {
	Repo string `json:"repo"`
	SHA  string `json:"sha"`
	Date string `json:"date"`
}

// JSONIPRecord is the JSON representation of one IP address found in commits.
type JSONIPRecord struct {
	IP             string         `json:"ip"`
	Classification string         `json:"classification"`
	CommitCount    int            `json:"commit_count"`
	FirstSeen      JSONOccurrence `json:"first_seen"`
	LastSeen       JSONOccurrence `json:"last_seen"`
}

// JSONOutput is the top-level JSON envelope.
type JSONOutput struct {
	Username string         `json:"username"`
	Records  []JSONRecord   `json:"records"`
	IPs      []JSONIPRecord `json:"ips"`
	Summary  JSONSummary    `json:"summary"`
}

// JSONSummary holds aggregate counts.
type JSONSummary struct {
	TotalAddresses int `json:"total_addresses"`
	Safe           int `json:"safe"`
	Warnings       int `json:"warnings"`
	Info           int `json:"info"`
	TotalIPs       int `json:"total_ips"`
	PublicIPs      int `json:"public_ips"`
	PrivateIPs     int `json:"private_ips"`
}

// PrintJSON writes the scan result as formatted JSON to w.
func PrintJSON(w io.Writer, result *github.ScanResult) error {
	records := sortedRecords(result.Records)

	out := JSONOutput{
		Username: result.Username,
		Records:  make([]JSONRecord, 0, len(records)),
		IPs:      make([]JSONIPRecord, 0, len(result.IPs)),
	}

	for _, rec := range records {
		cl := classify.Classify(rec.Email)
		jr := JSONRecord{
			Email:          rec.Email,
			Names:          rec.Names,
			Classification: string(cl),
			CommitCount:    rec.CommitCount,
			FirstSeen: JSONOccurrence{
				Repo: rec.FirstSeen.Repo,
				SHA:  shortSHA(rec.FirstSeen.SHA),
				Date: FormatDate(rec.FirstSeen.Date),
			},
			LastSeen: JSONOccurrence{
				Repo: rec.LastSeen.Repo,
				SHA:  shortSHA(rec.LastSeen.SHA),
				Date: FormatDate(rec.LastSeen.Date),
			},
		}
		out.Records = append(out.Records, jr)

		switch cl {
		case classify.Safe:
			out.Summary.Safe++
		case classify.Warning:
			out.Summary.Warnings++
		default:
			out.Summary.Info++
		}
	}
	out.Summary.TotalAddresses = len(records)

	for _, rec := range sortedIPRecords(result.IPs) {
		cl := classify.ClassifyIP(rec.IP)
		out.IPs = append(out.IPs, JSONIPRecord{
			IP:             rec.IP,
			Classification: string(cl),
			CommitCount:    rec.CommitCount,
			FirstSeen: JSONOccurrence{
				Repo: rec.FirstSeen.Repo,
				SHA:  shortSHA(rec.FirstSeen.SHA),
				Date: FormatDate(rec.FirstSeen.Date),
			},
			LastSeen: JSONOccurrence{
				Repo: rec.LastSeen.Repo,
				SHA:  shortSHA(rec.LastSeen.SHA),
				Date: FormatDate(rec.LastSeen.Date),
			},
		})
		if cl == classify.IPPublic {
			out.Summary.PublicIPs++
		} else {
			out.Summary.PrivateIPs++
		}
	}
	out.Summary.TotalIPs = len(result.IPs)

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		return fmt.Errorf("encoding JSON: %w", err)
	}
	return nil
}

func shortSHA(sha string) string {
	if len(sha) >= 7 {
		return sha[:7]
	}
	return sha
}

// splitRepo extracts owner/repo from a full name.
func splitRepo(fullName string) (owner, repo string) {
	parts := strings.SplitN(fullName, "/", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return "", fullName
}

var _ = splitRepo // used by callers that may import this
