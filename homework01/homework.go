package homework01

import (
	"sort"
)

// 1. 只出现一次的数字
// 给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。
func SingleNumber(nums []int) int {
	// XOR: a^a=0, a^0=a, so pairs cancel out and only the single number remains
	result := 0
	for _, v := range nums {
		result ^= v
	}
	return result
}

// Original implementation (map counting, O(n) space):
// func SingleNumber(nums []int) int {
// 	var resultMap = make(map[int]int)
// 	for _, v := range nums {
// 		resultMap[v]++
// 	}
// 	for k, v := range resultMap {
// 		if v == 1 {
// 			return k
// 		}
// 	}
// 	return 0
// }

// 2. 回文数
// 判断一个整数是否是回文数
func IsPalindrome(x int) bool {
	// Negatives are never palindromes; multiples of 10 (except 0) lose trailing zeros when reversed
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}
	// Reverse the second half of the number and compare with the first half
	rev := 0
	for x > rev {
		rev = rev*10 + x%10
		x /= 10
	}
	return x == rev || x == rev/10
}

// Original implementation (math.Pow per position, float precision risk on large numbers):
// func IsPalindrome(x int) bool {
// 	var str string = strconv.Itoa(x)
// 	var temp, leftLength int = x, len(str) - 1
// 	for leftLength > 0 {
// 		var divider = int(math.Pow(10, float64(leftLength)))
// 		if temp%10 != temp/divider {
// 			return false
// 		}
// 		temp = (temp % divider) / 10
// 		leftLength -= 2
// 	}
// 	return true
// }

// 3. 有效的括号
// 给定一个只包括 '(', ')', '{', '}', '[', ']' 的字符串，判断字符串是否有效
func IsValid(s string) bool {
	// Map each closing bracket to its matching opening bracket
	pairs := map[rune]rune{')': '(', ']': '[', '}': '{'}
	var stack []rune
	for _, char := range s {
		switch char {
		case '(', '{', '[':
			stack = append(stack, char)
		default:
			// Closing bracket (or any invalid char, since pairs[char] is 0) must match stack top
			if len(stack) == 0 || stack[len(stack)-1] != pairs[char] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}

// Original implementation (three duplicated pop-check branches):
// func IsValid(s string) bool {
// 	var stack []rune
// 	for _, char := range s {
// 		switch char {
// 		case '(', '{', '[':
// 			stack = append(stack, char)
// 		case ')':
// 			if len(stack) == 0 || stack[len(stack)-1] != '(' {
// 				return false
// 			}
// 			stack = stack[:len(stack)-1]
// 		case '}':
// 			if len(stack) == 0 || stack[len(stack)-1] != '{' {
// 				return false
// 			}
// 			stack = stack[:len(stack)-1]
// 		case ']':
// 			if len(stack) == 0 || stack[len(stack)-1] != '[' {
// 				return false
// 			}
// 			stack = stack[:len(stack)-1]
// 		default:
// 			return false
// 		}
// 	}
// 	if len(stack) == 0 {
// 		return true
// 	}
// 	return false
// }

// 4. 最长公共前缀
// 查找字符串数组中的最长公共前缀
func LongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	// Vertical scan: compare each column of strs[0] against all other strings
	for i := 0; i < len(strs[0]); i++ {
		c := strs[0][i]
		for _, s := range strs[1:] {
			if i >= len(s) || s[i] != c {
				return strs[0][:i]
			}
		}
	}
	return strs[0]
}

// Original implementation (horizontal shrink, O(m^2) per string in the worst case):
// func LongestCommonPrefix(strs []string) string {
// 	var prefix string
// 	if len(strs) == 0 {
// 		return prefix
// 	}
// 	prefix = strs[0]
// 	for i := 1; i < len(strs); i++ {
// 		if len(strs[i]) < len(prefix) {
// 			prefix = prefix[:len(strs[i])]
// 		}
// 		for len(prefix) > 0 && strs[i][:len(prefix)] != prefix {
// 			prefix = prefix[:len(prefix)-1]
// 		}
// 		if len(prefix) < 1 {
// 			break
// 		}
// 	}
// 	return prefix
// }

// 5. 加一
// 给定一个由整数组成的非空数组所表示的非负整数，在该数的基础上加一
func PlusOne(digits []int) []int {
	// Copy input to avoid mutating the caller's data (side effects)
	result := append([]int(nil), digits...)
	for i := len(result) - 1; i >= 0; i-- {
		if result[i] < 9 {
			result[i]++
			return result
		}
		result[i] = 0
	}
	// All digits were 9: prepend a carry digit
	return append([]int{1}, result...)
}

// Original implementation (in-place mutation of input; separate overflow branch):
// func PlusOne(digits []int) []int {
// 	for i := len(digits) - 1; i >= 0; i-- {
// 		if digits[i] < 9 {
// 			digits[i]++
// 			return digits
// 		}
// 		digits[i] = 0
// 	}
// 	newDigits := make([]int, len(digits)+1)
// 	newDigits[0] = 1
// 	return newDigits
// }

// 6. 删除有序数组中的重复项
// 给你一个有序数组 nums ，请你原地删除重复出现的元素，使每个元素只出现一次，返回删除后数组的新长度。
// 不要使用额外的数组空间，你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。
func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	i := 0
	for j := 1; j < len(nums); j++ {
		if nums[j] != nums[i] {
			i++
			nums[i] = nums[j]
		}
	}
	return i + 1
}

// Original implementation (with the i != j self-assignment guard):
// func RemoveDuplicates(nums []int) int {
// 	if len(nums) == 0 {
// 		return 0
// 	}
// 	i := 0
// 	for j := 1; j < len(nums); j++ {
// 		if nums[j] != nums[i] {
// 			i++
// 			if i != j {
// 				nums[i] = nums[j]
// 			}
// 		}
// 	}
// 	return i + 1
// }

// 7. 合并区间
// 以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
// 请你合并所有重叠的区间，并返回一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间。
func Merge(intervals [][]int) [][]int {
	var result [][]int
	if len(intervals) == 0 {
		return result
	}

	// Copy input to avoid mutating the caller's data (side effects)
	merged := make([][]int, len(intervals))
	for i, iv := range intervals {
		merged[i] = append([]int(nil), iv...)
	}

	// Sort intervals by start time
	sort.Slice(merged, func(i, j int) bool {
		return merged[i][0] < merged[j][0]
	})

	current := merged[0]
	for i := 1; i < len(merged); i++ {
		if current[1] >= merged[i][0] { // Overlapping intervals
			current[1] = max(current[1], merged[i][1])
		} else {
			result = append(result, current)
			current = merged[i]
		}
	}
	result = append(result, current)
	return result
}

// Original implementation (in-place sort and mutation of input):
// func Merge(intervals [][]int) [][]int {
// 	var result [][]int
// 	if len(intervals) == 0 {
// 		return result
// 	}
//
// 	// Sort intervals by start time
// 	sort.Slice(intervals, func(i, j int) bool {
// 		return intervals[i][0] < intervals[j][0]
// 	})
//
// 	current := intervals[0]
// 	for i := 1; i < len(intervals); i++ {
// 		if current[1] >= intervals[i][0] { // Overlapping intervals
// 			current[1] = max(current[1], intervals[i][1])
// 		} else {
// 			result = append(result, current)
// 			current = intervals[i]
// 		}
// 	}
// 	result = append(result, current)
// 	return result
// }

// 8. 两数之和
// 给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数
func TwoSum(nums []int, target int) []int {
	var numMap = make(map[int]int)
	for i, num := range nums {
		complement := target - num
		if j, ok := numMap[complement]; ok {
			return []int{j, i}
		}
		numMap[num] = i
	}
	return nil
}
