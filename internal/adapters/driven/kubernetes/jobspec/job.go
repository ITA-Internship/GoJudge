package jobspec

import (
	"math"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const jobNamePrefix = "submission-"

// BuildJob returns the Job that evaluates one submission
func BuildJob(c Config, s Submission) (*batchv1.Job, error) {
	err := c.Validate()
	if err != nil {
		return nil, err
	}
	err = s.validate(c)
	if err != nil {
		return nil, err
	}

	return &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      jobName(s),
			Namespace: c.Namespace,
		},
		Spec: batchv1.JobSpec{
			BackoffLimit:            new(int32(0)), // retries are done by judge, not by Kubernetes
			ActiveDeadlineSeconds:   new(int64(seconds(s.TimeLimit + c.StartupBudget))),
			TTLSecondsAfterFinished: new(int32(seconds(c.TTLAfterFinished))),
			Template: corev1.PodTemplateSpec{
				Spec: podSpec(c, s),
			},
		},
	}, nil
}

func jobName(s Submission) string {
	return jobNamePrefix + s.ID.String()
}

func seconds(d time.Duration) float64 {
	return math.Ceil(d.Seconds())
}
