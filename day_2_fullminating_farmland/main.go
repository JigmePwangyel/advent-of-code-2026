// r -> 1
// o -> 2
// y -> 3
// g -> 4
// b -> 5
// v -> 6

// WAYPOINT IS ALWAYS -> ROYGBV
// ROBOT always move forward never backwards

//INPUT -> obbvb
// [r, o, y, g, b, v]

//start pointer at index 0 (r)
// current_index - initial_index 1 - 0 => 1
// 4 - 1 => 3
// 4 - 4 => (loop) means 1 round so its 6
// 5 - 4 => 1
// 4 - 5 => -1 for negatives (i can always do size 5 + negative number) => 6 -1 => 5

package main

import "fmt"

var WAYPOINT_MAP = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

var PART_2_WAYPOINT_MAP = map[string]int{
	"r": 0,
	"v": 1,
	"b": 2,
	"g": 3,
	"y": 4,
	"o": 5,
}

func main() {
	robot_program := get_input()
	fmt.Println(find_distance((robot_program)))
	sorted_robot_program := sort_robots_program(robot_program)
	fmt.Println(find_distance((sorted_robot_program)))
}

func find_distance(robot_program string) int {
	total_distance := 0

	current_robot_position := 0
	previous_robot_position := 0

	for _, v := range robot_program {
		previous_robot_position = current_robot_position
		current_robot_position = WAYPOINT_MAP[string(v)]
		current_distance_travelled := current_robot_position - previous_robot_position

		if current_distance_travelled == 0 {
			total_distance += len(WAYPOINT_MAP)
			continue
		}

		if current_distance_travelled < 0 {
			total_distance += (len(WAYPOINT_MAP) + current_distance_travelled)
			continue
		}

		total_distance += current_distance_travelled
	}

	return total_distance
}

// SORT least to highest based on the differnece between current value and any value in the program
// A robt always travel from r to v therefore we try to sort on this fact that r is the highest as it loops
// v which is the second highest it can travel from r and b the third and so on
// Bubble sorting the way out of this solution haha 🫧

func sort_robots_program(robot_program string) string {
	copy_program := []byte(robot_program)
	lenght := len(robot_program)

	for i := 0; i < lenght-1; i++ {
		swapped := false

		for j := 0; j < lenght-i-1; j++ {
			if PART_2_WAYPOINT_MAP[string(copy_program[j])] > PART_2_WAYPOINT_MAP[string(copy_program[j+1])] {
				swapped = true
				temp := copy_program[j]
				copy_program[j] = copy_program[j+1]
				copy_program[j+1] = temp
			}
		}
		if swapped == false {
			break
		}
	}
	return string(copy_program)
}

func get_input() string {
	var s string

	fmt.Scan(&s)

	return s
}
