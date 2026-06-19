package languages

type Greecelanguage struct {
	Name  string
	Count int
}

func (gl *Greecelanguage) IncreaseCountIfRuneIsLanguage(r rune) {
	if r >= 1072 && r <= 1103 || r >= 1040 && r <= 1071 {
		gl.Count++
	}
}

func (e Greecelanguage) GetName() string {
	return e.Name
}

func (e Greecelanguage) GetCount() int {
	return e.Count
}
