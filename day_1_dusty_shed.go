// Get all the input and make it in an array
// Loop each item. For each item add in a hash, where key is the item and value the frequency of its occurance
// From the final Hash find the top 3 item and find their product

package main

import "fmt"

func main() {
	container_ids := read_input()
	counts := build_number_hash(container_ids)
	top_three := get_top_three(counts)
	product := multiply(top_three[:])
	fmt.Print(product)
}

func get_least_occuring_three(counts map[int]int) [3]int {
	var bottom_three_arr [3]int

	return bottom_three_arr
}

func multiply(top_three []int) int {
	product := 1

	for _, n := range top_three {
		product *= n
	}

	return product
}

func get_top_three(counts map[int]int) [3]int {
	var top_three_arr [3]int
	highest_freq := 0
	second_highest_freq := 0
	third_highest_freq := 0

	for item, freq := range counts {
		if freq > highest_freq {
			top_three_arr[2] = top_three_arr[1]
			top_three_arr[1] = top_three_arr[0]
			top_three_arr[0] = item

			highest_freq = freq
			second_highest_freq = counts[top_three_arr[1]]
			third_highest_freq = counts[top_three_arr[2]]

			continue
		}

		if freq > second_highest_freq {
			top_three_arr[2] = top_three_arr[1]
			top_three_arr[1] = item
			second_highest_freq = counts[top_three_arr[1]]
			third_highest_freq = counts[top_three_arr[2]]
			continue
		}

		if freq > third_highest_freq {
			top_three_arr[2] = item
			third_highest_freq = counts[top_three_arr[2]]
			continue
		}
	}
	return top_three_arr
}

func build_number_hash(container_ids []int) map[int]int {
	counts := make(map[int]int)

	for i := 0; i < len(container_ids)-1; i++ {
		counts[container_ids[i]]++
	}
	return counts
}

func read_input() []int {
	var numbers []int
	var number int

	for {
		_, err := fmt.Scan(&number)

		if err != nil {
			break
		}

		numbers = append(numbers, number)
	}

	return numbers
}
