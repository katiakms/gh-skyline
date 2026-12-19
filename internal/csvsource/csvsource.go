// Package source provides GitHub contribution data loaded from CSV files.
package source

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/github/gh-skyline/internal/types"
)

// LoadCSV reads date,count rows and returns contribution counts grouped by day.
func LoadCSV(path string) (map[time.Time]int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}

	out := make(map[time.Time]int)
	for i, r := range rows {
		if len(r) < 2 {
			return nil, fmt.Errorf("linha %d: esperava date,count", i+1)
		}
		dateText := strings.TrimPrefix(r[0], "\uFEFF")
		if i == 0 && dateText == "date" {
			continue // cabeçalho
		}
		d, err := time.Parse("2006-01-02", dateText)
		if err != nil {
			return nil, fmt.Errorf("linha %d: data inválida %q", i+1, dateText)
		}
		n, err := strconv.Atoi(r[1])
		if err != nil {
			return nil, fmt.Errorf("linha %d: count inválido %q", i+1, r[1])
		}
		out[d] += n // soma se a data repetir
	}
	return out, nil
}

// Client lê contagens por dia de um CSV e imita o client do GitHub.
type Client struct {
	counts map[time.Time]int
	name   string
}

// NewClient carrega o CSV. name aparece no modelo (no lugar do usuário).
func NewClient(path, name string) (*Client, error) {
	counts, err := LoadCSV(path)
	if err != nil {
		return nil, err
	}
	if name == "" {
		name = "skyline"
	}
	return &Client{counts: counts, name: name}, nil
}

// GetAuthenticatedUser devolve o nome configurado.
func (c *Client) GetAuthenticatedUser() (string, error) {
	return c.name, nil
}

// GetUserJoinYear devolve o menor ano presente no CSV.
func (c *Client) GetUserJoinYear(_ string) (int, error) {
	min := 0
	for d := range c.counts {
		if min == 0 || d.Year() < min {
			min = d.Year()
		}
	}
	if min == 0 {
		return time.Now().Year(), nil
	}
	return min, nil
}

type week = struct {
	ContributionDays []types.ContributionDay `json:"contributionDays"`
}

// FetchContributions monta as semanas (domingo a sábado) do ano pedido.
func (c *Client) FetchContributions(_ string, year int) (*types.ContributionsResponse, error) {
	resp := &types.ContributionsResponse{}
	resp.User.Login = c.name
	cal := &resp.User.ContributionsCollection.ContributionCalendar

	var cur []types.ContributionDay
	flush := func() {
		if len(cur) > 0 {
			cal.Weeks = append(cal.Weeks, week{ContributionDays: cur})
			cur = nil
		}
	}

	end := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC)
	for d := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC); !d.After(end); d = d.AddDate(0, 0, 1) {
		if d.Weekday() == time.Sunday {
			flush()
		}
		n := c.counts[d]
		cal.TotalContributions += n
		cur = append(cur, types.ContributionDay{
			ContributionCount: n,
			Date:              d.Format("2006-01-02"),
		})
	}
	flush()
	return resp, nil
}
