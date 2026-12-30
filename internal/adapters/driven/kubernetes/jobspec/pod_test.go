package jobspec

import (
	"slices"
	"strconv"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestPodSpec(t *testing.T) {
	c := validConfig()
	l := validLimits()
	memory := memoryQuantity(l)
	pod := podSpec(c, l)

	if pod.RuntimeClassName == nil || *pod.RuntimeClassName != "gvisor-nonet" {
		t.Errorf("RuntimeClassName = %v, want %q", pod.RuntimeClassName, "gvisor-nonet")
	}

	if pod.RestartPolicy != corev1.RestartPolicyNever {
		t.Errorf("RestartPolicy = %q, want %q", pod.RestartPolicy, corev1.RestartPolicyNever)
	}

	if len(pod.Containers) != 1 {
		t.Fatalf("len(Containers) = %d, want 1", len(pod.Containers))
	}

	if got := pod.Containers[0].Image; got != c.Image {
		t.Errorf("Image = %q, want %q", got, c.Image)
	}
	if got := pod.Containers[0].ImagePullPolicy; got != corev1.PullIfNotPresent {
		t.Errorf("ImagePullPolicy = %q, want %q", got, corev1.PullIfNotPresent)
	}

	res := pod.Containers[0].Resources

	for name, list := range map[string]corev1.ResourceList{"limits": res.Limits, "requests": res.Requests} {
		if got := list[corev1.ResourceMemory]; got.Cmp(memory) != 0 {
			t.Errorf("%s memory = %s, want %s", name, got.String(), memory.String())
		}
		if got := list[corev1.ResourceCPU]; got.Cmp(c.CPULimit) != 0 {
			t.Errorf("%s cpu = %s, want %s", name, got.String(), c.CPULimit.String())
		}
	}

	// /tmp: a size-limited emptyDir declared in the Pod and mounted into the container
	if len(pod.Volumes) != 1 {
		t.Fatalf("len(Volumes) = %d, want 1", len(pod.Volumes))
	}
	volume := pod.Volumes[0]
	if volume.EmptyDir == nil || volume.EmptyDir.SizeLimit == nil {
		t.Fatal("volume must be an emptyDir with a size limit")
	}
	if got := volume.EmptyDir.SizeLimit; got.Cmp(c.TmpSizeLimit) != 0 {
		t.Errorf("tmp size limit = %s, want %s", got.String(), c.TmpSizeLimit.String())
	}

	mounts := pod.Containers[0].VolumeMounts
	if len(mounts) != 1 {
		t.Fatalf("len(VolumeMounts) = %d, want 1", len(mounts))
	}
	if got := mounts[0].MountPath; got != "/tmp" {
		t.Errorf("MountPath = %q, want %q", got, "/tmp")
	}
	if got := mounts[0].Name; got != volume.Name {
		t.Errorf("mounted volume = %q, want %q", got, volume.Name)
	}
}

func TestPodSpec_Security(t *testing.T) {
	pod := podSpec(validConfig(), validLimits())

	if pod.AutomountServiceAccountToken == nil || *pod.AutomountServiceAccountToken {
		t.Error("service account token must not be mounted")
	}
	if pod.EnableServiceLinks == nil || *pod.EnableServiceLinks {
		t.Error("service links must be disabled")
	}

	// Pod level
	podSC := pod.SecurityContext
	if podSC == nil {
		t.Fatal("Pod SecurityContext is not set")
	}
	if podSC.RunAsNonRoot == nil || !*podSC.RunAsNonRoot {
		t.Error("RunAsNonRoot must be true")
	}
	if podSC.RunAsUser == nil || *podSC.RunAsUser == 0 {
		t.Error("RunAsUser must be set to a non-root UID")
	}
	if podSC.RunAsGroup == nil || *podSC.RunAsGroup == 0 {
		t.Error("RunAsGroup must be set to a non-root GID")
	}
	if podSC.SeccompProfile == nil || podSC.SeccompProfile.Type != corev1.SeccompProfileTypeRuntimeDefault {
		t.Error("seccomp profile must be RuntimeDefault")
	}

	// Container level
	sc := pod.Containers[0].SecurityContext
	if sc == nil {
		t.Fatal("container SecurityContext is not set")
	}
	if sc.AllowPrivilegeEscalation == nil || *sc.AllowPrivilegeEscalation {
		t.Error("AllowPrivilegeEscalation must be false")
	}
	if sc.ReadOnlyRootFilesystem == nil || !*sc.ReadOnlyRootFilesystem {
		t.Error("ReadOnlyRootFilesystem must be true")
	}
	if sc.Capabilities == nil || !slices.Contains(sc.Capabilities.Drop, "ALL") {
		t.Error("all capabilities must be dropped")
	}
}

func TestPodSpec_PassesTimeLimit(t *testing.T) {
	l := validLimits()
	pod := podSpec(validConfig(), l)

	want := corev1.EnvVar{Name: "GOJUDGE_TIME_LIMIT_MS", Value: strconv.FormatInt(l.Time.Milliseconds(), 10)}

	if !slices.Contains(pod.Containers[0].Env, want) {
		t.Errorf("Env = %v, want it to contain %v", pod.Containers[0].Env, want)
	}
}

func TestPodSpec_GoWritesOnlyToTmp(t *testing.T) {
	env := podSpec(validConfig(), validLimits()).Containers[0].Env

	for _, want := range []corev1.EnvVar{
		{Name: "HOME", Value: "/tmp"},
		{Name: "GOTMPDIR", Value: "/tmp"},
		{Name: "GOCACHE", Value: "/tmp/go-build"},
	} {
		if !slices.Contains(env, want) {
			t.Errorf("Env = %v, want it to contain %v", env, want)
		}
	}
}

func TestPodSpec_PassesCompileBudget(t *testing.T) {
	env := podSpec(validConfig(), validLimits()).Containers[0].Env

	want := corev1.EnvVar{Name: "GOJUDGE_COMPILE_BUDGET_MS", Value: "20000"}

	if !slices.Contains(env, want) {
		t.Errorf("Env = %v, want it to contain %v", env, want)
	}
}
