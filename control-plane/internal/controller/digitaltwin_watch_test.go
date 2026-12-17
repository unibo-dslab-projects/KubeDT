package controller

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/config"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
	"unibo-dslab-projects.github.io/kubedt/common/builder"
)

var _ = Describe("DigitalTwin dependency watches", func() {
	It("re-renders a twin when its Template changes", func() {
		ctx, cancel := context.WithCancel(context.Background())
		DeferCleanup(cancel)

		mgr, err := ctrl.NewManager(cfg, ctrl.Options{
			Scheme:  scheme.Scheme,
			Metrics: metricsserver.Options{BindAddress: "0"},
			// Controller names must be unique per process; other specs may set up managers too.
			Controller: config.Controller{SkipNameValidation: ptr.To(true)},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect((&DigitalTwinReconciler{Client: mgr.GetClient(), Scheme: mgr.GetScheme()}).SetupWithManager(mgr)).To(Succeed())
		go func() {
			defer GinkgoRecover()
			Expect(mgr.Start(ctx)).To(Succeed())
		}()

		twin := createConstantTwin(ctx, "watched")
		// A twin has a single evaluator for all its computed properties, listed in its pod labels.
		evaluatedProperties := func() (string, error) {
			name := builder.WorkloadName(twin.Name, "", "evaluator")
			deployment := &appsv1.Deployment{}
			if err := k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: "default"}, deployment); err != nil {
				return "", err
			}
			return deployment.Spec.Template.Labels["properties"], nil
		}
		Eventually(evaluatedProperties, 10*time.Second, 100*time.Millisecond).Should(Equal("answer"))

		By("Waiting until the twin has settled, so no reconcile triggered by the twin itself is pending")
		resourceVersion := func() string {
			current := &kubedtv1.DigitalTwin{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{Name: twin.Name, Namespace: "default"}, current)).To(Succeed())
			return current.ResourceVersion
		}
		Eventually(func() bool {
			before := resourceVersion()
			time.Sleep(2 * time.Second)
			return resourceVersion() == before
		}, 20*time.Second).Should(BeTrue())

		By("Adding a property to the Template of a twin that has already been rendered")
		template := &kubedtv1.Template{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "tpl-watched", Namespace: "default"}, template)).To(Succeed())
		template.Spec.Properties = append(template.Spec.Properties, kubedtv1.TemplateProperties{
			Name:    "double",
			Exposed: true,
			Source:  &kubedtv1.PropertySource{Kind: kubedtv1.SourceExpression, Expression: ptr.To("{{answer}} * 2"), Type: kubedtv1.IntType},
		})
		Expect(k8sClient.Update(ctx, template)).To(Succeed())

		// Well within the 10s after which the reconciler requeues a twin that is not Available yet,
		// so only the Template watch can make this pass.
		Eventually(evaluatedProperties, 5*time.Second, 100*time.Millisecond).Should(Equal("answer-double"))
	})
})
