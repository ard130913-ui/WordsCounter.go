package languages

type EnglishLanguage struct {
	Name  string
	Count int
}

func (e *EnglishLanguage) IncreaseCountIfRuneIsLanguage(r rune) {
	if r >= 97 && r <= 122 || r >= 65 && r <= 90 {
		e.Count++
	}
}

func (e EnglishLanguage) GetName() string {
	return e.Name
}

func (e EnglishLanguage) GetCount() int {
	return e.Count
}
