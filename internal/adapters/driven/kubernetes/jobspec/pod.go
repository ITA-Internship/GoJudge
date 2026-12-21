package jobspec

import corev1 "k8s.io/api/core/v1"

func podSpec(c Config, s Submission) corev1.PodSpec {
	// TODO: runtimeClassName (FR-19), securityContext, read-only root filesystem, /tmp emptyDir, no SA token (FR-20), requests = limits (FR-22)
	return corev1.PodSpec{
		RestartPolicy: corev1.RestartPolicyNever,
	}
}
