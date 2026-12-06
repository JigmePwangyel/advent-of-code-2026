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

func main() {
	robot_program := get_input()
	fmt.Println(find_distance((robot_program)))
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

func get_input() string {
	var s string

	fmt.Scan(&s)

	return s
}
