package wiki

import (
	"fmt"
	"os"
	"strings"
)

// ReadScanMembers lists recorded members from a regular index file.
// An absent file or block returns (nil, nil).
func ReadScanMembers(indexPath string) ([]Member, error) {
	content, err := readRealmIndex(indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("wiki: read scan members: %w", err)
	}
	return parseScanMembers(content), nil
}

// ParseScanMembers lists the members recorded in wiki index content.
func ParseScanMembers(data []byte) []Member {
	return parseScanMembers(string(data))
}

func parseScanMembers(content string) []Member {
	blockContent := extractBlockContent(content)
	if blockContent == "" {
		return nil
	}

	var members []Member
	for _, line := range strings.Split(blockContent, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "<repo ") {
			continue
		}
		path := attrValue(line, "path")
		status := attrValue(line, "status")
		summary := attrValue(line, "summary")
		signals := attrValue(line, "signals")
		if path == "" || status == "" {
			continue
		}
		m := Member{
			Path:   path,
			Status: status,
		}
		if summary != "" {
			m.SummaryPath = summary
		}
		if signals != "" {
			m.SignalsPath = signals
		}
		members = append(members, m)
	}
	return members
}
