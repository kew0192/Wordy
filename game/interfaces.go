package game

type WordsAdder interface{
	AddWords(MaxWordLen int, MaxWords int) [][]rune,error
}
