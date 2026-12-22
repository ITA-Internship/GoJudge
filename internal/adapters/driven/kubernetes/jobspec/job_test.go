package jobspec

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"k8s.io/apimachinery/pkg/util/validation"
)

func TestBuildJob(t *testing.T) {
	job, err := BuildJob(validConfig(), validSubmission())
	if err != nil {
		t.Fatalf("BuildJob: %v", err)
	}

	if got, want := job.Name, "submission-d916c178-d2d9-4f44-96c3-44b5d33a9cfb"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}
	if got, want := job.Namespace, "judge"; got != want {
		t.Errorf("Namespace = %q, want %q", got, want)
	}
	if job.Spec.BackoffLimit == nil || *job.Spec.BackoffLimit != 0 {
		t.Errorf("BackoffLimit = %v, want 0", job.Spec.BackoffLimit)
	}
	if job.Spec.ActiveDeadlineSeconds == nil || *job.Spec.ActiveDeadlineSeconds != 60 {
		t.Errorf("ActiveDeadlineSeconds = %v, want 60", job.Spec.ActiveDeadlineSeconds)
	}
	if job.Spec.TTLSecondsAfterFinished == nil || *job.Spec.TTLSecondsAfterFinished != 300 {
		t.Errorf("TTLSecondsAfterFinished = %v, want 300", job.Spec.TTLSecondsAfterFinished)
	}
}

func TestBuildJob_RoundsDurationsUp(t *testing.T) {
	c := validConfig()
	c.ActiveDeadline = 5500 * time.Millisecond
	c.TTLAfterFinished = 1500 * time.Millisecond

	job, err := BuildJob(c, validSubmission())
	if err != nil {
		t.Fatalf("BuildJob: %v", err)
	}
	if got := *job.Spec.ActiveDeadlineSeconds; got != 6 {
		t.Errorf("ActiveDeadlineSeconds = %d, want 6", got)
	}
	if got := *job.Spec.TTLSecondsAfterFinished; got != 2 {
		t.Errorf("TTLSecondsAfterFinished = %d, want 2", got)
	}
}

func TestBuildJob_InvalidInput(t *testing.T) {
	tests := []struct {
		name string
		c    Config
		s    Submission
	}{
		{"invalid config", Config{}, validSubmission()},
		{"invalid submission", validConfig(), Submission{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			job, err := BuildJob(tc.c, tc.s)
			if err == nil {
				t.Fatal("BuildJob: expected an error")
			}
			if job != nil {
				t.Fatalf("BuildJob returned a Job with an error: %+v", job)
			}
		})
	}
}

func TestJobName(t *testing.T) {
	s := validSubmission()
	retry := s
	retry.TimeLimit = time.Second

	if jobName(s) != jobName(retry) {
		t.Error("JobName differs for the same submission")
	}

	other := validSubmission()
	other.ID = uuid.MustParse("0b6f3c1e-7a52-4d0e-9f3a-2c8e5b1d4a70")
	if jobName(s) == jobName(other) {
		t.Error("JobName is the same for different submissions")
	}

	if errs := validation.IsDNS1123Label(jobName(s)); len(errs) > 0 {
		t.Errorf("JobName %q is not a valid DNS-1123 label: %v", jobName(s), errs)
	}
}
