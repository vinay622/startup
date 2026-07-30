package matching

import (
	"database/sql"
	"fmt"
	"math"
	"strings"

	"giveandget/internal/database"
	"giveandget/internal/notify"

	"github.com/google/uuid"
)

type Engine struct{}

type MatchCandidate struct {
	GiveID          string
	GetID           string
	GiverID         string
	ReceiverID      string
	Score           float64
	Explanation     string
	MatchType       string
}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) Run(eventID, roundID string, roundNumber int) ([]string, error) {
	// Get all active participants who have submitted gives and gets
	participants, err := e.getActiveParticipants(eventID)
	if err != nil {
		return nil, err
	}
	if len(participants) < 2 {
		return nil, fmt.Errorf("need at least 2 participants")
	}

	// Get all previously matched pairs to avoid duplicates
	previousPairs, err := e.getPreviousPairs(eventID)
	if err != nil {
		return nil, err
	}

	// Get blocks for this event
	blocks, err := e.getBlocks(eventID)
	if err != nil {
		return nil, err
	}

	// Build give/get lookup
	gives, err := e.getGives(eventID)
	if err != nil {
		return nil, err
	}
	gets, err := e.getGets(eventID)
	if err != nil {
		return nil, err
	}

	// Generate all possible match candidates
	var candidates []MatchCandidate
	for _, giver := range participants {
		for _, receiver := range participants {
			if giver == receiver {
				continue
			}
			if previousPairs[fmt.Sprintf("%s-%s", giver, receiver)] {
				continue
			}
			if blocks[fmt.Sprintf("%s-%s", giver, receiver)] || blocks[fmt.Sprintf("%s-%s", receiver, giver)] {
				continue
			}

			giverGives := gives[giver]
			receiverGets := gets[receiver]

			for _, g := range giverGives {
				for _, gt := range receiverGets {
					score, explanation := e.scoreMatch(g, gt)
					candidates = append(candidates, MatchCandidate{
						GiveID:      g.ID,
						GetID:       gt.ID,
						GiverID:     giver,
						ReceiverID:  receiver,
						Score:       score,
						Explanation: explanation,
						MatchType:   "direct",
					})
				}
			}

			// Also try reciprocal matching
			giverGets := gets[giver]
			receiverGives := gives[receiver]
			for _, g := range giverGets {
				for _, gt := range receiverGives {
					score, explanation := e.scoreMatch(gt, g)
					if score > 0.3 {
						candidates = append(candidates, MatchCandidate{
							GiveID:      gt.ID,
							GetID:       g.ID,
							GiverID:     receiver,
							ReceiverID:  giver,
							Score:       score * 0.85,
							Explanation: "Reciprocal: " + explanation,
							MatchType:   "reciprocal",
						})
					}
				}
			}
		}
	}

	// Sort candidates by score descending
	e.sortByScore(candidates)

	// Greedy assignment avoiding conflicts
	usedGivers := make(map[string]bool)
	usedReceivers := make(map[string]bool)
	usedGives := make(map[string]bool)
	usedGets := make(map[string]bool)
	participantCount := make(map[string]int)

	var matchIDs []string
	for _, c := range candidates {
		if usedGivers[c.GiverID] || usedReceivers[c.ReceiverID] {
			continue
		}
		if usedGives[c.GiveID] || usedGets[c.GetID] {
			continue
		}

		// Balance participant exposure
		if participantCount[c.GiverID] >= 1 || participantCount[c.ReceiverID] >= 1 {
			continue
		}

		matchID := uuid.New().String()
		_, err := database.DB.Exec(
			`INSERT INTO matches (id, event_id, round_id, giver_id, receiver_id, give_id, get_id, match_type, score, score_explanation, status)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'proposed')`,
			matchID, eventID, roundID, c.GiverID, c.ReceiverID, c.GiveID, c.GetID, c.MatchType, c.Score, c.Explanation,
		)
		if err != nil {
			continue
		}

		usedGivers[c.GiverID] = true
		usedReceivers[c.ReceiverID] = true
		usedGives[c.GiveID] = true
		usedGets[c.GetID] = true
		participantCount[c.GiverID]++
		participantCount[c.ReceiverID]++
		matchIDs = append(matchIDs, matchID)

		// Send notifications
		notify.Create(c.GiverID, "match_found", "New Match!",
			fmt.Sprintf("You've been matched with someone who needs your help"), map[string]interface{}{
				"match_id": matchID, "event_id": eventID, "role": "giver",
			})
		notify.Create(c.ReceiverID, "match_found", "New Match!",
			fmt.Sprintf("Someone can help with what you need"), map[string]interface{}{
				"match_id": matchID, "event_id": eventID, "role": "receiver",
			})
	}

	return matchIDs, nil
}

func (e *Engine) scoreMatch(give giveInfo, get getInfo) (float64, string) {
	var score float64
	var reasons []string

	// Category match (highest weight)
	if give.CategoryID == get.CategoryID {
		score += 0.4
		reasons = append(reasons, "same category")
	}

	// Tag overlap
	if len(give.Tags) > 0 && len(get.Tags) > 0 {
		giveTagSet := make(map[string]bool)
		for _, t := range give.Tags {
			giveTagSet[strings.ToLower(t)] = true
		}
		matchCount := 0
		for _, t := range get.Tags {
			if giveTagSet[strings.ToLower(t)] {
				matchCount++
			}
		}
		tagScore := float64(matchCount) / math.Max(float64(len(give.Tags)), float64(len(get.Tags)))
		score += tagScore * 0.3
		if matchCount > 0 {
			reasons = append(reasons, fmt.Sprintf("%d shared tags", matchCount))
		}
	}

	return math.Min(score, 1.0), strings.Join(reasons, ", ")
}

func (e *Engine) sortByScore(candidates []MatchCandidate) {
	for i := 0; i < len(candidates); i++ {
		for j := i + 1; j < len(candidates); j++ {
			if candidates[j].Score > candidates[i].Score {
				candidates[i], candidates[j] = candidates[j], candidates[i]
			}
		}
	}
}

type giveInfo struct {
	ID         string
	UserID     string
	CategoryID string
	Tags       []string
}

type getInfo struct {
	ID         string
	UserID     string
	CategoryID string
	Tags       []string
}

func (e *Engine) getActiveParticipants(eventID string) ([]string, error) {
	rows, err := database.DB.Query(
		`SELECT em.user_id FROM event_memberships em
		 WHERE em.event_id = $1 AND em.status = 'approved'
		 AND EXISTS (SELECT 1 FROM gives g WHERE g.user_id = em.user_id AND g.event_id = $1 AND g.is_active = true)
		 AND EXISTS (SELECT 1 FROM gets gt WHERE gt.user_id = em.user_id AND gt.event_id = $1 AND gt.is_active = true)`,
		eventID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var participants []string
	for rows.Next() {
		var p string
		rows.Scan(&p)
		participants = append(participants, p)
	}
	return participants, nil
}

func (e *Engine) getPreviousPairs(eventID string) (map[string]bool, error) {
	pairs := make(map[string]bool)
	rows, err := database.DB.Query(
		`SELECT giver_id, receiver_id FROM matches WHERE event_id = $1 AND status NOT IN ('declined', 'skipped')`,
		eventID,
	)
	if err != nil {
		return pairs, err
	}
	defer rows.Close()

	for rows.Next() {
		var g, r string
		rows.Scan(&g, &r)
		pairs[fmt.Sprintf("%s-%s", g, r)] = true
		pairs[fmt.Sprintf("%s-%s", r, g)] = true
	}
	return pairs, nil
}

func (e *Engine) getBlocks(eventID string) (map[string]bool, error) {
	blocks := make(map[string]bool)
	rows, err := database.DB.Query(`SELECT blocker_id, blocked_id FROM blocks`)
	if err != nil {
		return blocks, err
	}
	defer rows.Close()

	for rows.Next() {
		var b, bl string
		rows.Scan(&b, &bl)
		blocks[fmt.Sprintf("%s-%s", b, bl)] = true
	}
	return blocks, nil
}

func (e *Engine) getGives(eventID string) (map[string][]giveInfo, error) {
	result := make(map[string][]giveInfo)
	rows, err := database.DB.Query(
		`SELECT id, user_id, COALESCE(category_id::text, ''), tags FROM gives WHERE event_id = $1 AND is_active = true`,
		eventID,
	)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var g giveInfo
		var catID sql.NullString
		var tags []string
		rows.Scan(&g.ID, &g.UserID, &catID, (*pqStringArray)(&tags))
		if catID.Valid {
			g.CategoryID = catID.String
		}
		g.Tags = tags
		result[g.UserID] = append(result[g.UserID], g)
	}
	return result, nil
}

func (e *Engine) getGets(eventID string) (map[string][]getInfo, error) {
	result := make(map[string][]getInfo)
	rows, err := database.DB.Query(
		`SELECT id, user_id, COALESCE(category_id::text, ''), tags FROM gets WHERE event_id = $1 AND is_active = true`,
		eventID,
	)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var g getInfo
		var catID sql.NullString
		var tags []string
		rows.Scan(&g.ID, &g.UserID, &catID, (*pqStringArray)(&tags))
		if catID.Valid {
			g.CategoryID = catID.String
		}
		g.Tags = tags
		result[g.UserID] = append(result[g.UserID], g)
	}
	return result, nil
}


