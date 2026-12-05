package main

import "fmt"

func getCount(path string) int {
	totalCount := 0
	pathSlice := [6]byte{'r', 'o', 'y', 'g', 'b', 'v'}
	for i := 0; i < len(path); i++ {
		if path[i] == pathSlice[totalCount%6] {
			totalCount += 6
			continue
		}
		for path[i] != pathSlice[totalCount%6] {
			totalCount++
		}
	}
	return totalCount
}

func rearrangeString(path string) string {
	chars := []byte("")
	charCount := make(map[byte]int)
	pathSlice := [6]byte{'r', 'v', 'b', 'g', 'y', 'o'}
	for i := 0; i < len(path); i++ {
		charCount[path[i]] += 1
	}
	for i := 0; i < len(pathSlice); i++ {
		for j := 0; j < charCount[pathSlice[i]]; j++ {
			chars = append(chars, pathSlice[i])
		}
	}
	return string(chars)
}

func main() {
	path := "orbvbrvbovbrbvrbbvgbrroogroogbvrgrvgvbvobboovbobbogbgrrvrgrvbogvgbgvbobvrobrvggbrvvbovbvbvvrvovvgrvrgrgoovvgrogbvogvgbbvovgggrvgvgggogovvgoorvgovvvvgrvbgggorbgogbovovvggvgorvvvorbrbrrbbgogggboroggrrgbvrrrbovvrvggvbovgrrrvvovgoovvobovggrrvbvobbvrvggvbovbvgogbrrorogrbrvvgrvgoborbbroogogovvovvoogovbrrovvbobrvgvooovgvvobrovgvgvvbvgvbrbvvbrorvogbbrrgbbbgrbbgvggobrvbbboggororvvgbobvvoogbrgrogrrrvorvgborvbobvvrbbbrgbbrbvbvgbvvvggorvgrvrbgorogrvvrbvvogbobggvgvgrvggoogggvgvvrvbgvvgbvovvrbbrvggbbvvgbgbgoorgobbvbobrorvobvovvvrrgovrgvvbgggrrrggbgrgrrggvorvgvovobrgbvgrgggbvvogbgoovbgbgrbgvgrvbvrvvovvrvoborovvrrbvvgobbrborvogrvbbrgbrbrbrbbbgbbovvrbvgvvobgboogrrgvogrvoorvobgroovrrgrobvvgovbvovggrovovgvvbggrvrrgvgbbrvrbvrogbrgbvoovvbovovbrvrrororvvbbvrvbgvvgobbgvovvbvbogvvrrrvbbvvgvbrgborgrvrboovvgbvbrvbrvorrrorrrvvobovbobobrbbbgbgvgggbrgvrrvggrogvbgvbrrvbrbobrrvrgogooggovovvrrrobvgrgooggvgogrrooovgrovgvrbgvogovgvogorobogvgrrogbgvgovbvbbvbgbbvvgoovvvgrgvgbvoborrorvbbvbvgbvvogboogogvobgggroogro"
	rearrangedPath := rearrangeString(path)
	fmt.Println(getCount(rearrangedPath))
}
