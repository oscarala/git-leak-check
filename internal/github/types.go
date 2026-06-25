package github

import "time"

// User represents a GitHub user.
type User struct {
	Login string `json:"login"`
	Name  string `json:"name"`
}

// Repo represents a GitHub repository.
type Repo struct {
	Name     string    `json:"name"`
	FullName string    `json:"full_name"`
	Fork     bool      `json:"fork"`
	Owner    RepoOwner `json:"owner"`
}

// RepoOwner holds minimal owner info.
type RepoOwner struct {
	Login string `json:"login"`
}

// CommitResponse is the /repos/{owner}/{repo}/commits list item.
type CommitResponse struct {
	SHA    string     `json:"sha"`
	Commit CommitData `json:"commit"`
}

// CommitData holds the inner commit object.
type CommitData struct {
	Author    CommitActor `json:"author"`
	Committer CommitActor `json:"committer"`
	Message   string      `json:"message"`
}

// CommitActor holds name, email, and date of an author/committer.
type CommitActor struct {
	Name  string    `json:"name"`
	Email string    `json:"email"`
	Date  time.Time `json:"date"`
}

// EmailRecord collects statistics for a single e-mail address seen in commits.
type EmailRecord struct {
	Email       string
	Names       []string
	FirstSeen   Occurrence
	LastSeen    Occurrence
	CommitCount int
}

// IPRecord collects statistics for a single IP address seen in commit messages.
type IPRecord struct {
	IP          string
	FirstSeen   Occurrence
	LastSeen    Occurrence
	CommitCount int
}

// Occurrence stores where an e-mail or IP address was first/last seen.
type Occurrence struct {
	Repo string
	SHA  string
	Date time.Time
}
