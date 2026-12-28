package views

type TextCheckIssue struct {
	Kind    string
	Message string
}

type TextCheckPreview struct {
	Original  string
	Corrected string
	Issues    []TextCheckIssue
}
