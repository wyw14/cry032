package solver

import (
	"sort"
	"strings"
)

type CandidateScore struct {
	CandidateID string
	Accepted    int
	Rejected    int
	Penalty     int
	Reasons     []string
}

func ScoreCandidate(candidateID string, accepted, rejected int, conflicts []string) CandidateScore {
	score := CandidateScore{CandidateID: candidateID, Accepted: accepted, Rejected: rejected, Reasons: append([]string(nil), conflicts...)}
	for _, conflict := range conflicts {
		if strings.Contains(strings.ToLower(conflict), "window") || strings.Contains(strings.ToLower(conflict), "restriction") {
			score.Penalty += 3
		} else {
			score.Penalty++
		}
	}
	return score
}

func RankScorecards(items []CandidateScore) []CandidateScore {
	result := append([]CandidateScore(nil), items...)
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Accepted != result[j].Accepted {
			return result[i].Accepted > result[j].Accepted
		}
		if result[i].Penalty != result[j].Penalty {
			return result[i].Penalty < result[j].Penalty
		}
		return result[i].CandidateID < result[j].CandidateID
	})
	return result
}
