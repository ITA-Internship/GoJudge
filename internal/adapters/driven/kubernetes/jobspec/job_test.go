package jobspec

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

func newTestBuilder(t *testing.T, c Config) *Builder {
	t.Helper()
	b, err := NewBuilder(c)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	return b
}

func TestNewBuilder_InvalidConfig(t *testing.T) {
	b, err := NewBuilder(Config{})
	if err == nil {
		t.Fatal("NewBuilder: expected an error")
	}
	if b != nil {
		t.Fatalf("NewBuilder returned a Builder with an error: %+v", b)
	}
}

func TestBuildJob(t *testing.T) {
	job, err := newTestBuilder(t, validConfig()).BuildJob(testSubmission, validLimits())
	if err != nil {
		t.Fatalf("BuildJob: %v", err)
	}

	if got, want := job.Name, "submission-d916c178-d2d9-4f44-96c3-44b5d33a9cfb"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}
	if got, want := job.Namespace, "judge"; got != want {
		t.Errorf("Namespace = %q, want %q", got, want)
	}
	if got, want := job.Labels["submission-id"], testSubmissionID.String(); got != want {
		t.Errorf("Job label submission-id = %q, want %q", got, want)
	}
	if got, want := job.Spec.Template.Labels["submission-id"], testSubmissionID.String(); got != want {
		t.Errorf("Pod label submission-id = %q, want %q", got, want)
	}
	if job.Spec.BackoffLimit == nil || *job.Spec.BackoffLimit != 0 {
		t.Errorf("BackoffLimit = %v, want 0", job.Spec.BackoffLimit)
	}
	if job.Spec.ActiveDeadlineSeconds == nil || *job.Spec.ActiveDeadlineSeconds != 32 {
		t.Errorf("ActiveDeadlineSeconds = %v, want 32 (2s time limit + 10s startup + 20s compile budget)", job.Spec.ActiveDeadlineSeconds)
	}
	if job.Spec.TTLSecondsAfterFinished == nil || *job.Spec.TTLSecondsAfterFinished != 300 {
		t.Errorf("TTLSecondsAfterFinished = %v, want 300", job.Spec.TTLSecondsAfterFinished)
	}
}

func TestBuildJob_RoundsDurationsUp(t *testing.T) {
	c := validConfig()
	c.TTLAfterFinished = 1500 * time.Millisecond
	l := validLimits()
	l.Time = 1500 * time.Millisecond

	job, err := newTestBuilder(t, c).BuildJob(testSubmission, l)
	if err != nil {
		t.Fatalf("BuildJob: %v", err)
	}
	if got := *job.Spec.ActiveDeadlineSeconds; got != 32 {
		t.Errorf("ActiveDeadlineSeconds = %d, want 32 (1.5s + 30s rounded up)", got)
	}
	if got := *job.Spec.TTLSecondsAfterFinished; got != 2 {
		t.Errorf("TTLSecondsAfterFinished = %d, want 2", got)
	}
}

func TestBuildJob_DeadlineFollowsTimeLimit(t *testing.T) {
	fast := validLimits()
	fast.Time = time.Second
	slow := validLimits()
	slow.Time = 5 * time.Second

	b := newTestBuilder(t, validConfig())

	fastJob, err := b.BuildJob(testSubmission, fast)
	if err != nil {
		t.Fatalf("BuildJob: %v", err)
	}
	slowJob, err := b.BuildJob(testSubmission, slow)
	if err != nil {
		t.Fatalf("BuildJob: %v", err)
	}

	if got := *fastJob.Spec.ActiveDeadlineSeconds; got != 31 {
		t.Errorf("1s time limit: ActiveDeadlineSeconds = %d, want 31", got)
	}
	if got := *slowJob.Spec.ActiveDeadlineSeconds; got != 35 {
		t.Errorf("5s time limit: ActiveDeadlineSeconds = %d, want 35", got)
	}
}

func TestBuildJob_InvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		sub     submission.Submission
		limits  problem.Limits
		wantErr error
	}{
		{"no submission ID", submission.Submission{}, validLimits(), ErrInvalidSubmission},
		{"invalid limits", testSubmission, problem.Limits{}, ErrInvalidLimits},
	}

	b := newTestBuilder(t, validConfig())
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			job, err := b.BuildJob(tc.sub, tc.limits)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if job != nil {
				t.Fatalf("BuildJob returned a Job with an error: %+v", job)
			}
		})
	}
}

func TestJobName(t *testing.T) {
	other := uuid.MustParse("0b6f3c1e-7a52-4d0e-9f3a-2c8e5b1d4a70")
	if jobName(testSubmissionID) == jobName(other) {
		t.Error("jobName is the same for different submissions")
	}

	if errs := validation.IsDNS1123Label(jobName(testSubmissionID)); len(errs) > 0 {
		t.Errorf("jobName %q is not a valid DNS-1123 label: %v", jobName(testSubmissionID), errs)
	}
}
