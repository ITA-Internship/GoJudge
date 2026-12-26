import type { ProblemDetails } from '../api/problems'

// Public reference problem fixtures copied from test/fixtures/testdata (public fields only).
export const BINARY_SEARCH_PROBLEM: ProblemDetails = {
  id: 'd916c178-d2d9-4f44-96c3-44b5d33a9cfb',
  title: 'Binary Search',
  difficulty: 800,
  statement:
    '# Binary Search\n\n' +
    'Find the index of `target` in a sorted slice of integers.\n\n' +
    'Implement in package `binarysearch`:\n\n' +
    '```go\n' +
    'func BinarySearch(nums []int, target int) int\n' +
    '```\n\n' +
    '## Rules\n\n' +
    '- `nums` is sorted in increasing order and has no duplicates.\n' +
    '- Return the index of `target`, or `-1` if it is not in `nums`\n' +
    '- `nums` may be empty\n\n' +
    '## Constraints\n\n' +
    '- `0 <= len(nums) <= 100000`\n' +
    '- `-1000000000 <= nums[i], target <= 1000000000`\n\n' +
    '## Example\n\n' +
    '`nums = [-1, 0, 3, 5, 9, 12]`, `target = 9` returns `4`.\n',
  package: 'binarysearch',
  symbol: 'func BinarySearch(nums []int, target int) int',
  starter_template:
    'package binarysearch\n\n' +
    'func BinarySearch(nums []int, target int) int {\n' +
    '\treturn -1\n' +
    '}\n',
}

export const SUM_HANDLER_PROBLEM: ProblemDetails = {
  id: 'b8d4e7f2-1a6c-4e95-8c3b-2f9a6d0e5b17',
  title: 'Sum Handler',
  difficulty: 900,
  statement:
    '# Sum Handler\n\n' +
    'Write an HTTP handler that adds two integers taken from the query string.\n\n' +
    'Implement in package `sumhandler`:\n\n' +
    '```go\n' +
    'func NewHandler() http.Handler\n' +
    '```\n\n' +
    '## Rules\n\n' +
    '- `GET` with integer parameters `a` and `b` returns status `200`, header\n' +
    '  `Content-Type: application/json` and body `{"sum": <a+b>}`.\n' +
    '- A missing or non-integer `a` or `b` returns status `400`.\n' +
    '- Any method other than `GET` returns status `405`.\n\n' +
    'The body of an error response is not checked.\n\n' +
    '## Constraints\n\n' +
    '- `-1000000000 <= a, b <= 1000000000`\n\n' +
    '## Example\n\n' +
    '`GET /sum?a=2&b=3` returns `200` with `{"sum":5}`.\n',
  package: 'sumhandler',
  symbol: 'func NewHandler() http.Handler',
  starter_template:
    'package sumhandler\n\n' +
    'import "net/http"\n\n' +
    '// NewHandler returns a handler that adds the query parameters a and b.\n' +
    'func NewHandler() http.Handler {\n' +
    '\treturn http.NotFoundHandler()\n' +
    '}\n',
}
