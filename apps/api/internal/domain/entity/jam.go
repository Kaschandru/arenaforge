package entity

import (
	"time"

	"github.com/google/uuid"
)

type JamStatus string

const (
	JamStatusDraft           JamStatus = "draft"
	JamStatusSubmissionsOpen JamStatus = "submissions_open"
	JamStatusVotingOpen      JamStatus = "voting_open"
	JamStatusCompleted       JamStatus = "completed"
	JamStatusCancelled       JamStatus = "cancelled"
)

type Jam struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	TenantID        uuid.UUID  `json:"tenant_id" db:"tenant_id"`
	Name            string     `json:"name" db:"name"`
	Slug            string     `json:"slug" db:"slug"`
	Theme           string     `json:"theme" db:"theme"`
	Description     string     `json:"description" db:"description"`
	Rules           string     `json:"rules" db:"rules"`
	Status          JamStatus  `json:"status" db:"status"`
	SubmissionStart *time.Time `json:"submission_start,omitempty" db:"submission_start"`
	SubmissionEnd   *time.Time `json:"submission_end,omitempty" db:"submission_end"`
	VotingStart     *time.Time `json:"voting_start,omitempty" db:"voting_start"`
	VotingEnd       *time.Time `json:"voting_end,omitempty" db:"voting_end"`
	MaxSubmissions  *int       `json:"max_submissions,omitempty" db:"max_submissions"`
	CreatedBy       uuid.UUID  `json:"created_by" db:"created_by"`
	StartAt         time.Time  `json:"start_at" db:"start_at"`
	EndAt           time.Time  `json:"end_at" db:"end_at"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}

type JamSubmission struct {
	ID          uuid.UUID `json:"id" db:"id"`
	JamID       uuid.UUID `json:"jam_id" db:"jam_id"`
	GameID      uuid.UUID `json:"game_id" db:"game_id"`
	DeveloperID uuid.UUID `json:"developer_id" db:"developer_id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	SubmittedAt time.Time `json:"submitted_at" db:"submitted_at"`
}

type JamVote struct {
	ID           uuid.UUID `json:"id" db:"id"`
	SubmissionID uuid.UUID `json:"submission_id" db:"submission_id"`
	VoterID      uuid.UUID `json:"voter_id" db:"voter_id"`
	Overall      int       `json:"overall" db:"overall"`
	Fun          *int      `json:"fun,omitempty" db:"fun"`
	Creativity   *int      `json:"creativity,omitempty" db:"creativity"`
	Technical    *int      `json:"technical,omitempty" db:"technical"`
	ThemeFit     *int      `json:"theme_fit,omitempty" db:"theme_fit"`
	Comment      string    `json:"comment" db:"comment"`
	VotedAt      time.Time `json:"voted_at" db:"voted_at"`
}

type JamResult struct {
	SubmissionID  uuid.UUID `json:"submission_id" db:"submission_id"`
	Rank          int       `json:"rank" db:"rank"`
	BayesianScore float64   `json:"bayesian_score" db:"bayesian_score"`
	VoteCount     int       `json:"vote_count" db:"vote_count"`
	AvgOverall    float64   `json:"avg_overall" db:"avg_overall"`
	AvgFun        float64   `json:"avg_fun" db:"avg_fun"`
	AvgCreativity float64   `json:"avg_creativity" db:"avg_creativity"`
	AvgTechnical  float64   `json:"avg_technical" db:"avg_technical"`
	AvgThemeFit   float64   `json:"avg_theme_fit" db:"avg_theme_fit"`
}
