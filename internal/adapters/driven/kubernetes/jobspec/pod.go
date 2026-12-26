package jobspec

import (
	corev1 "k8s.io/api/core/v1"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
)

// runnerUID is the non-root user of the runner process.
// It has to be agreed with the runner image (INF-12b).
const runnerUID int64 = 65532

// runtimeClass selects the gVisor handler with network=none
const runtimeClass = "gvisor-nonet"

func podSpec(c Config, limits problem.Limits) corev1.PodSpec {
	resources := corev1.ResourceList{
		corev1.ResourceCPU:    c.CPULimit,
		corev1.ResourceMemory: memoryQuantity(limits),
	}

	return corev1.PodSpec{
		RestartPolicy:                corev1.RestartPolicyNever,
		RuntimeClassName:             new(runtimeClass),
		AutomountServiceAccountToken: new(false),
		SecurityContext: &corev1.PodSecurityContext{
			RunAsNonRoot: new(true),
			RunAsUser:    new(runnerUID),
			RunAsGroup:   new(runnerUID),
			SeccompProfile: &corev1.SeccompProfile{
				Type: corev1.SeccompProfileTypeRuntimeDefault,
			},
		},
		Volumes: []corev1.Volume{{
			Name: "tmp",
			VolumeSource: corev1.VolumeSource{
				EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: &c.TmpSizeLimit},
			},
		}},

		Containers: []corev1.Container{{
			Name:  "runner",
			Image: c.Image,
			Resources: corev1.ResourceRequirements{
				Limits:   resources,
				Requests: resources,
			},
			SecurityContext: &corev1.SecurityContext{
				AllowPrivilegeEscalation: new(false),
				ReadOnlyRootFilesystem:   new(true),
				Capabilities: &corev1.Capabilities{
					Drop: []corev1.Capability{"ALL"},
				},
			},
			VolumeMounts: []corev1.VolumeMount{{
				Name:      "tmp",
				MountPath: "/tmp",
			}},
		}},
	}
}
