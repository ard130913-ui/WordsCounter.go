package languages

type RussianLanguage struct {
	Name  string
	Count int
}

func (rl *RussianLanguage) IncreaseCountIfRuneIsLanguage(r rune) {
	if r >= 1072 && r <= 1103 || r >= 1040 && r <= 1071 {
		rl.Count++
	}
}

func (e RussianLanguage) GetName() string {
	return e.Name
}

func (e RussianLanguage) GetCount() int {
	return e.Count
}
