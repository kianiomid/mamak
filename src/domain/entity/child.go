package entity

type SubjectSummary struct {
	Subject        string
	TotalQuestions int
	CorrectAnswers int
}

type ChildSummary struct {
	ChildID  string
	Subjects []SubjectSummary
}
