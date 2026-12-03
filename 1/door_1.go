package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func convertToInt(strNumber string) int {
        n, err := strconv.Atoi(strNumber)
        if err != nil {
                panic(err)
        }

        return n
}

func getThreeMostAndLeastOccurringNumbers(lines []string) (int, int, int, int, int, int) {
        occurancesByNumber := make(map[int]int)
        for i := 0; i < len(lines); i++ {
                number := convertToInt(lines[i])
                occurancesByNumber[number] = occurancesByNumber[number] + 1
        }

        sumOfOccurrances := 0
        numbers := make([]int, 0, len(occurancesByNumber))
        for number, occurrances := range occurancesByNumber {
                numbers = append(numbers, number)
                sumOfOccurrances += occurrances
        }

        sort.Slice(numbers, func(i, j int) bool {
                ci, cj := occurancesByNumber[numbers[i]], occurancesByNumber[numbers[j]]
                if ci != cj {
                        return ci > cj
                }
                return numbers[i] < numbers[j]
        })

        first, second, third := numbers[0], numbers[1], numbers[2]
        length := len(numbers)
        antepenultimate, penultimate, ultimate := numbers[length-3], numbers[length-2], numbers[length-1]


        return first, second, third, antepenultimate, penultimate, ultimate
}

func solveForStringSlice(lines []string) (int, int) {
        first, second, third, antepenultimate, penultimate, ultimate := getThreeMostAndLeastOccurringNumbers(lines)
        fmt.Println("Most occurring three:")
        fmt.Println(first)
        fmt.Println(second)
        fmt.Println(third)

        fmt.Println("Least occurring three:")
        fmt.Println(antepenultimate)
        fmt.Println(penultimate)
        fmt.Println(ultimate)
        

        return first * second * third, antepenultimate * penultimate * ultimate
}

func main() {
        data, err := os.ReadFile("1/input.txt")
        if err != nil {
                panic(err)
        }
        lines := strings.Split(strings.TrimSpace(string(data)), "\n")
        solution1, solution2 := solveForStringSlice(lines)
        
        fmt.Print("First half solution: ")
        fmt.Println(solution1)
        fmt.Print("Second half solution: ")
        fmt.Println(solution2)
}