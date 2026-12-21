package jobspec

import (
	"fmt"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func Build(c Config, s Submission) (*batchv1.Job, error) {
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := s.validate(c); err != nil {
		return nil, fmt.Errorf("submission: %w", err)
	}

	// TODO: name from s.ID (FR-12), backoffLimit 0 (FR-08), activeDeadlineSeconds, ttlSecondsAfterFinished (FR-26)
	return &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{Namespace: c.Namespace},
		Spec: batchv1.JobSpec{
			Template: corev1.PodTemplateSpec{
				Spec: podSpec(c, s),
			},
		},
	}, nil
}
