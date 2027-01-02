package jobspec

import (
	"strconv"

	corev1 "k8s.io/api/core/v1"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
)

const (
	// runnerUID is the non-root user of the runner process.
	// It has to be agreed with the runner image (INF-12b).
	runnerUID int64 = 65532

	// runtimeClass selects the gVisor handler with network=none
	runtimeClass = "gvisor-nonet"

	runnerContainerName = "runner"

	// tmpVolumeName is the size-limited emptyDir mounted at tmpMountPath
	tmpVolumeName = "tmp"
	tmpMountPath  = "/tmp"

	// timeLimitEnv carries the test time limit, in milliseconds, to the runner.
	// The name and format have to be agreed with the runner image (INF-12b).
	timeLimitEnv = "GOJUDGE_TIME_LIMIT_MS"

	// compileBudgetEnv carries the compile budget, in milliseconds, to the runner
	compileBudgetEnv = "GOJUDGE_COMPILE_BUDGET_MS"

	// outputLimitEnv carries the output limit, in bytes, to the runner
	outputLimitEnv = "GOJUDGE_OUTPUT_LIMIT_BYTES"
)

func podSpec(c Config, limits problem.Limits) corev1.PodSpec {
	resources := corev1.ResourceList{
		corev1.ResourceCPU:    c.CPULimit,
		corev1.ResourceMemory: memoryQuantity(limits),
	}

	return corev1.PodSpec{
		RestartPolicy:                corev1.RestartPolicyNever,
		RuntimeClassName:             new(runtimeClass),
		AutomountServiceAccountToken: new(false),
		EnableServiceLinks:           new(false),
		SecurityContext: &corev1.PodSecurityContext{
			RunAsNonRoot: new(true),
			RunAsUser:    new(runnerUID),
			RunAsGroup:   new(runnerUID),
			SeccompProfile: &corev1.SeccompProfile{
				Type: corev1.SeccompProfileTypeRuntimeDefault,
			},
		},
		Volumes: []corev1.Volume{{
			Name: tmpVolumeName,
			VolumeSource: corev1.VolumeSource{
				EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: &c.TmpSizeLimit},
			},
		}},

		Containers: []corev1.Container{{
			Name:            runnerContainerName,
			Image:           c.Image,
			ImagePullPolicy: corev1.PullIfNotPresent,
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
				Name:      tmpVolumeName,
				MountPath: tmpMountPath,
			}},
			Env: []corev1.EnvVar{
				{Name: timeLimitEnv, Value: strconv.FormatInt(limits.Time.Milliseconds(), 10)},
				{Name: compileBudgetEnv, Value: strconv.FormatInt(c.CompileBudget.Milliseconds(), 10)},
				{Name: outputLimitEnv, Value: strconv.FormatInt(c.OutputLimit.Value(), 10)},
				// the root filesystem is read-only, so Go may write only under /tmp
				{Name: "HOME", Value: tmpMountPath},
				{Name: "GOTMPDIR", Value: tmpMountPath},
				{Name: "GOCACHE", Value: tmpMountPath + "/go-build"},
			},
		}},
	}
}
