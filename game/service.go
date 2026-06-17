package game
import (
	"math/rand"
)
func NewGrid() *Grid {
    return &Grid{
        Words: []string{},
        Grid: [][]rune{},
    }
}
func (g *Grid) AddWords(MaxWordLen int, MaxWords int) ([][]rune,error){
	filtered := []string{}
    for _, word := range g.Words {
        if len(word) <= MaxWordLen {
            filtered = append(filtered, word)
        }
    }
    g.Words = filtered
	grid := make([][]rune, MaxWords)
    for i := range grid {
        grid[i] = make([]rune, MaxWordLen)
        for j := range grid[i] {
            grid[i][j] = '_'
        }
    }
	rand.Seed(time.Now().UnixNano())
	index := rand.Intn(len(g.Words))
	FirstWord := g.Words[index]
	for i := 0; i < len(FirstWord);i++{
		g.Grid[i][0] = FirstWord[i]
	}
	for i := 0 ; i < Maxwords; i++{
		
	}
}