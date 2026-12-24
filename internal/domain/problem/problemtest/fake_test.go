package problemtest_test

import (
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/ITA-Internship/GoJudge/internal/domain/problem/problemtest"
)

// The in-memory double passes the same contract as the PostgreSQL adapter
// (internal/adapters/driven/postgres, integration tests).
func TestFakeRepository_Contract(t *testing.T) {
	problemtest.RunRepositoryContract(t, func(*testing.T) problem.Repository {
		return problemtest.NewFakeRepository()
	})
}
