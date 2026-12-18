# Binary Search

Find the index of `target` in a sorted slice of integers.

Implement in package `binarysearch`:

```go
func BinarySearch(nums []int, target int) int
```

## Rules

- `nums` is sorted in increasing order and has no duplicates.
- Return the index of `target`, or `-1` if it is not in `nums`
- `nums` may be empty

## Constraints

- `0 <= len(nums) <= 100000`
- `-1000000000 <= nums[i], target <= 1000000000`

## Example

`nums = [-1, 0, 3, 5, 9, 12]`, `target = 9` returns `4`.
