package routes_test

// Tests for the endpoint policy (F01-02b, issue #86).
//
// TODO(F01-02b):
//   - access matrix: (method, path, caller: anonymous / bad token /
//     learner / administrator) -> expected status (200, 401, 403, 404);
//   - a route without a policy is refused and not reachable (AC-17);
//   - the route check fails for a route added directly with router.Get.
