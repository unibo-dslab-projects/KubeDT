package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
)

var _ = Describe("Source protocol switch", func() {
	It("replaces the workload of the previous protocol", func() {
		ctx := context.Background()
		key := types.NamespacedName{Name: "switching", Namespace: "default"}
		deploymentKey := types.NamespacedName{Name: key.Name + "-deployment", Namespace: key.Namespace}
		cronJobKey := types.NamespacedName{Name: key.Name + "-cronjob", Namespace: key.Namespace}
		exists := func(k types.NamespacedName, obj client.Object) bool {
			err := k8sClient.Get(ctx, k, obj)
			Expect(client.IgnoreNotFound(err)).To(Succeed())
			return !errors.IsNotFound(err)
		}

		source := &kubedtv1.Source{
			ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
			Spec: kubedtv1.SourceSpec{
				Protocol: kubedtv1.ProtocolMQTT,
				ConnectionOptions: kubedtv1.ConnectionOptions{
					Host:        "mqtt://example.com",
					MqttOptions: &kubedtv1.MqttConnectionOptions{Topic: "test"},
				},
			},
		}
		Expect(k8sClient.Create(ctx, source)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(ctx, source)).To(Succeed())
			// No garbage collector in envtest.
			for k, obj := range map[types.NamespacedName]client.Object{deploymentKey: &appsv1.Deployment{}, cronJobKey: &batchv1.CronJob{}} {
				if exists(k, obj) {
					Expect(k8sClient.Delete(ctx, obj)).To(Succeed())
				}
			}
		})
		r := &SourceReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
		reconcileSource := func() {
			_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: key})
			Expect(err).NotTo(HaveOccurred())
		}

		reconcileSource()
		Expect(exists(deploymentKey, &appsv1.Deployment{})).To(BeTrue())

		By("Switching to a batch protocol")
		Expect(k8sClient.Get(ctx, key, source)).To(Succeed())
		source.Spec.Protocol = kubedtv1.ProtocolHTTPPolling
		source.Spec.ConnectionOptions = kubedtv1.ConnectionOptions{
			Host:               "https://example.com/value",
			HttpPollingOptions: &kubedtv1.HttpPollingConnectionOptions{},
			JobSpec:            &kubedtv1.CronJobSpec{Schedule: "*/5 * * * *"},
		}
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		reconcileSource()
		Expect(exists(cronJobKey, &batchv1.CronJob{})).To(BeTrue())
		Expect(exists(deploymentKey, &appsv1.Deployment{})).To(BeFalse())

		By("Switching back to a streaming protocol")
		Expect(k8sClient.Get(ctx, key, source)).To(Succeed())
		source.Spec.Protocol = kubedtv1.ProtocolMQTT
		source.Spec.ConnectionOptions = kubedtv1.ConnectionOptions{
			Host:        "mqtt://example.com",
			MqttOptions: &kubedtv1.MqttConnectionOptions{Topic: "test"},
		}
		Expect(k8sClient.Update(ctx, source)).To(Succeed())
		reconcileSource()
		Expect(exists(deploymentKey, &appsv1.Deployment{})).To(BeTrue())
		Expect(exists(cronJobKey, &batchv1.CronJob{})).To(BeFalse())
	})
})
