/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	kubedtv1 "unibo-dslab-projects.github.io/kubedt/api/v1"
)

var _ = Describe("DigitalTwin Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-resource"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default", // TODO(user):Modify as needed
		}
		digitaltwin := &kubedtv1.DigitalTwin{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind DigitalTwin")
			err := k8sClient.Get(ctx, typeNamespacedName, digitaltwin)
			if err != nil && errors.IsNotFound(err) {
				template := &kubedtv1.Template{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: "default",
					},
					Spec: kubedtv1.TemplateSpec{
						// A twin needs something to deploy: one constant, so no Source is needed.
						Properties: []kubedtv1.TemplateProperties{{
							Name:    "answer",
							Exposed: true,
							Source: &kubedtv1.PropertySource{
								Kind:       kubedtv1.SourceExpression,
								Expression: ptr.To("42"),
								Type:       kubedtv1.IntType,
							},
						}},
					},
				}
				resource := &kubedtv1.DigitalTwin{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: "default",
					},
					Spec: kubedtv1.DigitalTwinSpec{
						Template: kubedtv1.TwinTemplate{
							Name: resourceName,
						},
						Includes: nil,
					},
				}
				Expect(k8sClient.Create(ctx, template)).To(Succeed())
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &kubedtv1.DigitalTwin{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance DigitalTwin")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
			template := &kubedtv1.Template{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, template)).To(Succeed())
			Expect(k8sClient.Delete(ctx, template)).To(Succeed())
			deleteTwinObjects(ctx, resourceName)
		})
		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			controllerReconciler := &DigitalTwinReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Creating the twin's Deployment and the Service in front of it")
			deployment := &appsv1.Deployment{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{Name: resourceName + "-digitaltwin", Namespace: "default"}, deployment)).To(Succeed())
			service := &corev1.Service{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, service)).To(Succeed())
			Expect(service.Spec.Selector).To(HaveKeyWithValue("component", deployment.Name))
		})

		It("clears a stale Available condition", func() {
			By("Marking the twin Available, as if its Deployments had been available once")
			twin := &kubedtv1.DigitalTwin{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, twin)).To(Succeed())
			meta.SetStatusCondition(&twin.Status.Conditions, metav1.Condition{
				Type: typeAvailable, Status: metav1.ConditionTrue, Reason: "Ready", Message: "was ready",
			})
			Expect(k8sClient.Status().Update(ctx, twin)).To(Succeed())

			By("Reconciling while no Deployment is available (envtest runs no Deployment controller)")
			controllerReconciler := &DigitalTwinReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			Expect(k8sClient.Get(ctx, typeNamespacedName, twin)).To(Succeed())
			available := meta.FindStatusCondition(twin.Status.Conditions, typeAvailable)
			Expect(available).NotTo(BeNil())
			Expect(available.Status).To(Equal(metav1.ConditionFalse))
			Expect(available.Reason).To(Equal("DeploymentsUnavailable"))
		})
	})
})
