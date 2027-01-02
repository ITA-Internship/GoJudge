package jobspec

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

const (
	jobNamePrefix     = "submission-"
	submissionIDLabel = "submission-id"
)

type Builder struct {
	config Config
}

func NewBuilder(c Config) (*Builder, error) {
	err := c.Validate()
	if err != nil {
		return nil, err
	}

	return &Builder{
		config: c,
	}, nil
}

// BuildJob returns the Job that evaluates one submission
func (b *Builder) BuildJob(sub submission.Submission, limits problem.Limits) (*batchv1.Job, error) {
	err := notNilUUID("submission ID", sub.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidSubmission, err)
	}

	err = validateLimits(limits, b.config)
	if err != nil {
		return nil, err
	}

	return &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      jobName(sub.ID),
			Namespace: b.config.Namespace,
			Labels:    labels(sub.ID),
		},
		Spec: batchv1.JobSpec{
			BackoffLimit:            new(int32(0)), // retries are done by judge, not by Kubernetes
			ActiveDeadlineSeconds:   new(int64(seconds(b.config.StartupBudget + b.config.CompileBudget + limits.Time))),
			TTLSecondsAfterFinished: new(int32(seconds(b.config.TTLAfterFinished))),
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels(sub.ID),
				},
				Spec: podSpec(b.config, limits),
			},
		},
	}, nil
}

func jobName(submissionID uuid.UUID) string {
	return jobNamePrefix + submissionID.String()
}

func seconds(d time.Duration) float64 {
	return math.Ceil(d.Seconds())
}

func labels(submissionID uuid.UUID) map[string]string {
	return map[string]string{submissionIDLabel: submissionID.String()}
}
