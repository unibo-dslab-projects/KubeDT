package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
)

var _ = Describe("Source credentials", func() {
	It("reads them from a Secret, and fails while the Secret is missing", func() {
		ctx := context.Background()
		key := types.NamespacedName{Name: "secured", Namespace: "default"}
		source := &kubedtv1.Source{
			ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
			Spec: kubedtv1.SourceSpec{
				Protocol: kubedtv1.ProtocolMQTT,
				ConnectionOptions: kubedtv1.ConnectionOptions{
					Host:        "mqtt://example.com",
					MqttOptions: &kubedtv1.MqttConnectionOptions{Topic: "test"},
					Username: &kubedtv1.StringOrKeyRef{SecretKeyRef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{Name: "mqtt-credentials"}, Key: "user",
					}},
				},
			},
		}
		Expect(k8sClient.Create(ctx, source)).To(Succeed())
		DeferCleanup(func() { Expect(k8sClient.Delete(ctx, source)).To(Succeed()) })

		// The suite's client is uncached, like the manager's API reader.
		r := &SourceReconciler{Client: k8sClient, Scheme: k8sClient.Scheme(), APIReader: k8sClient}
		_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).To(MatchError(ContainSubstring("mqtt-credentials")))

		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "mqtt-credentials", Namespace: "default"},
			Data:       map[string][]byte{"user": []byte("alice")},
		}
		Expect(k8sClient.Create(ctx, secret)).To(Succeed())
		DeferCleanup(func() { Expect(k8sClient.Delete(ctx, secret)).To(Succeed()) })

		_, err = r.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())
		deployment := &appsv1.Deployment{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "secured-deployment", Namespace: "default"}, deployment)).To(Succeed())
		DeferCleanup(func() { Expect(k8sClient.Delete(ctx, deployment)).To(Succeed()) })
	})
})
