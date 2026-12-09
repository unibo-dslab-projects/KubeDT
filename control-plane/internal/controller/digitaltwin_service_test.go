package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
)

// createConstantTwin creates a DigitalTwin named name, with a Template holding one constant.
func createConstantTwin(ctx context.Context, name string) *kubedtv1.DigitalTwin {
	template := &kubedtv1.Template{
		ObjectMeta: metav1.ObjectMeta{Name: "tpl-" + name, Namespace: "default"},
		Spec: kubedtv1.TemplateSpec{Properties: []kubedtv1.TemplateProperties{{
			Name:    "answer",
			Exposed: true,
			Source:  &kubedtv1.PropertySource{Kind: kubedtv1.SourceExpression, Expression: ptr.To("42"), Type: kubedtv1.IntType},
		}}},
	}
	Expect(k8sClient.Create(ctx, template)).To(Succeed())
	twin := &kubedtv1.DigitalTwin{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       kubedtv1.DigitalTwinSpec{Template: kubedtv1.TwinTemplate{Name: template.Name}},
	}
	Expect(k8sClient.Create(ctx, twin)).To(Succeed())
	DeferCleanup(func() {
		Expect(ignoreNotFound(k8sClient.Delete(ctx, twin))).To(Succeed())
		Expect(ignoreNotFound(k8sClient.Delete(ctx, template))).To(Succeed())
		deleteTwinObjects(ctx, name)
	})
	return twin
}

func ignoreNotFound(err error) error {
	if errors.IsNotFound(err) {
		return nil
	}
	return err
}

func reconcileTwin(ctx context.Context, name string) error {
	r := &DigitalTwinReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
	_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: types.NamespacedName{Name: name, Namespace: "default"}})
	return err
}

var _ = Describe("DigitalTwin Service", func() {
	ctx := context.Background()

	It("does not take over an unrelated Service with the twin's name", func() {
		unrelated := &corev1.Service{
			ObjectMeta: metav1.ObjectMeta{Name: "taken", Namespace: "default"},
			Spec: corev1.ServiceSpec{
				Selector: map[string]string{"app": "something-else"},
				Ports:    []corev1.ServicePort{{Name: "mqtt", Port: 1883}},
			},
		}
		Expect(k8sClient.Create(ctx, unrelated)).To(Succeed())
		DeferCleanup(func() { Expect(k8sClient.Delete(ctx, unrelated)).To(Succeed()) })
		createConstantTwin(ctx, "taken")

		Expect(reconcileTwin(ctx, "taken")).To(MatchError(ContainSubstring("not managed by this resource")))

		Expect(k8sClient.Get(ctx, keyOf(unrelated), unrelated)).To(Succeed())
		Expect(unrelated.Spec.Selector).To(Equal(map[string]string{"app": "something-else"}))
		twin := &kubedtv1.DigitalTwin{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "taken", Namespace: "default"}, twin)).To(Succeed())
		degraded := meta.FindStatusCondition(twin.Status.Conditions, typeDegraded)
		Expect(degraded).NotTo(BeNil())
		Expect(degraded.Reason).To(Equal("NameConflict"))
	})

	It("derives a valid Service name when the twin's is not one", func() {
		createConstantTwin(ctx, "1st.twin")

		Expect(reconcileTwin(ctx, "1st.twin")).To(Succeed())

		twin := &kubedtv1.DigitalTwin{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "1st.twin", Namespace: "default"}, twin)).To(Succeed())
		Expect(twin.Status.ServiceName).NotTo(BeEmpty())
		Expect(validation.IsDNS1035Label(twin.Status.ServiceName)).To(BeEmpty())
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: twin.Status.ServiceName, Namespace: "default"}, &corev1.Service{})).To(Succeed())
	})

	It("deletes Services it controls under an old name", func() {
		twin := createConstantTwin(ctx, "renamed")
		old := &corev1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "renamed-digitaltwin",
				Namespace: "default",
				Labels:    map[string]string{"app": "digitaltwin"},
				OwnerReferences: []metav1.OwnerReference{{
					APIVersion: kubedtv1.GroupVersion.String(), Kind: "DigitalTwin",
					Name: twin.Name, UID: twin.UID, Controller: ptr.To(true),
				}},
			},
			Spec: corev1.ServiceSpec{Ports: []corev1.ServicePort{{Name: "ws", Port: 1234}}},
		}
		Expect(k8sClient.Create(ctx, old)).To(Succeed())

		Expect(reconcileTwin(ctx, "renamed")).To(Succeed())

		err := k8sClient.Get(ctx, keyOf(old), &corev1.Service{})
		Expect(errors.IsNotFound(err)).To(BeTrue(), "the old Service should be gone, got %v", err)
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "renamed", Namespace: "default"}, &corev1.Service{})).To(Succeed())
	})
})

func keyOf(o metav1.Object) types.NamespacedName {
	return types.NamespacedName{Name: o.GetName(), Namespace: o.GetNamespace()}
}

// deleteTwinObjects deletes the Deployments and Services of the twin named name. envtest runs no
// garbage collector, so they would otherwise outlive the twin, and a twin later created with the
// same name (and a new UID) would rightly refuse to take them over.
func deleteTwinObjects(ctx context.Context, name string) {
	var deployments appsv1.DeploymentList
	Expect(k8sClient.List(ctx, &deployments, client.InNamespace("default"), client.MatchingLabels{"digitaltwin": name})).To(Succeed())
	for i := range deployments.Items {
		Expect(ignoreNotFound(k8sClient.Delete(ctx, &deployments.Items[i]))).To(Succeed())
	}
	var services corev1.ServiceList
	Expect(k8sClient.List(ctx, &services, client.InNamespace("default"), client.MatchingLabels{"digitaltwin": name})).To(Succeed())
	for i := range services.Items {
		Expect(ignoreNotFound(k8sClient.Delete(ctx, &services.Items[i]))).To(Succeed())
	}
}
