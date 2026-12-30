/*
Copyright 2023. projectsveltos.io. All rights reserved.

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

package executor_test

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	"github.com/go-logr/zapr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/zap"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	appsv1alpha1 "gianlucam76/k8s-cleaner/api/v1alpha1"
	"gianlucam76/k8s-cleaner/internal/controller/executor"

	libsveltosv1beta1 "github.com/projectsveltos/libsveltos/api/v1beta1"
)

var _ = Describe("Worker", func() {
	var ns *corev1.Namespace

	BeforeEach(func() {
		ns = &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: randomString(),
			},
		}

		Expect(k8sClient.Create(context.TODO(), ns)).To(Succeed())
	})

	AfterEach(func() {
		if ns != nil {
			currentNamespace := &corev1.Namespace{}
			Expect(k8sClient.Get(context.TODO(),
				types.NamespacedName{Name: ns.Name}, currentNamespace)).To(Succeed())
			Expect(k8sClient.Delete(context.TODO(), currentNamespace)).To(Succeed())
		}
	})

	It("fetchResources gets all resources", func() {
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: ns.Name,
				Name:      randomString(),
			},
		}

		Expect(k8sClient.Create(context.TODO(), secret)).To(Succeed())
		matchingResources := &appsv1alpha1.ResourceSelector{
			Kind:      kindSecret,
			Group:     "",
			Version:   apiVersionV1,
			Namespace: secret.Namespace,
		}

		list, err := executor.FetchResources(context.TODO(), matchingResources, logr.Logger{})
		Expect(err).To(BeNil())
		Expect(len(list)).To(Equal(1))
	})

	It("fetchResources gets resources considering all namespaces matching NamespaceSelector", func() {
		key := randomString()
		value := randomString()

		ns1 := &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: randomString(),
				Labels: map[string]string{
					key:            value,
					randomString(): randomString(),
				},
			},
		}

		Expect(k8sClient.Create(context.TODO(), ns1)).To(Succeed())
		Expect(waitForObject(context.TODO(), k8sClient, ns1)).To(Succeed())

		secret1 := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: ns1.Name,
				Name:      randomString(),
			},
		}

		Expect(k8sClient.Create(context.TODO(), secret1)).To(Succeed())
		Expect(waitForObject(context.TODO(), k8sClient, secret1)).To(Succeed())

		ns2 := &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: randomString(),
				Labels: map[string]string{
					key:            value,
					randomString(): randomString(),
				},
			},
		}

		Expect(k8sClient.Create(context.TODO(), ns2)).To(Succeed())
		Expect(waitForObject(context.TODO(), k8sClient, ns2)).To(Succeed())

		secret2 := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: ns2.Name,
				Name:      randomString(),
			},
		}

		Expect(k8sClient.Create(context.TODO(), secret2)).To(Succeed())
		Expect(waitForObject(context.TODO(), k8sClient, secret2)).To(Succeed())

		ns3 := &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: randomString(),
				Labels: map[string]string{
					randomString(): randomString(),
				},
			},
		}

		Expect(k8sClient.Create(context.TODO(), ns3)).To(Succeed())
		Expect(waitForObject(context.TODO(), k8sClient, ns3)).To(Succeed())

		secret3 := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: ns3.Name,
				Name:      randomString(),
			},
		}

		Expect(k8sClient.Create(context.TODO(), secret3)).To(Succeed())
		Expect(waitForObject(context.TODO(), k8sClient, secret3)).To(Succeed())

		matchingResources := &appsv1alpha1.ResourceSelector{
			Kind:              kindSecret,
			Group:             "",
			Version:           apiVersionV1,
			NamespaceSelector: fmt.Sprintf("%s=%s", key, value),
		}

		list, err := executor.FetchResources(context.TODO(), matchingResources, logr.Logger{})
		Expect(err).To(BeNil())
		Expect(len(list)).To(Equal(2)) // Contains secret1 and secret2 but not secret3
	})

	It("fetchResources gets all resources with proper labels", func() {
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: ns.Name,
				Name:      randomString(),
				Labels: map[string]string{
					randomString(): randomString(),
				},
			},
		}
		Expect(k8sClient.Create(context.TODO(), secret)).To(Succeed())

		key := randomString()
		value := randomString()
		secret2 := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: ns.Name,
				Name:      randomString(),
				Labels: map[string]string{
					key: value,
				},
			},
		}

		Expect(k8sClient.Create(context.TODO(), secret2)).To(Succeed())
		matchingResources := &appsv1alpha1.ResourceSelector{
			Kind:    kindSecret,
			Group:   "",
			Version: apiVersionV1,
			LabelFilters: []libsveltosv1beta1.LabelFilter{
				{
					Key:       key,
					Operation: libsveltosv1beta1.OperationEqual,
					Value:     value,
				},
			},
		}

		list, err := executor.FetchResources(context.TODO(), matchingResources, logr.Logger{})
		Expect(err).To(BeNil())
		Expect(len(list)).To(Equal(1))
		Expect(list[0].GetName()).To(Equal(secret2.Name))
	})

	It("getNamespaces gets all namespaces matching namespaceSelector", func() {
		key := randomString()
		value := randomString()

		ns1 := corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: randomString(),
				Labels: map[string]string{
					key:            value,
					randomString(): randomString(),
				},
			},
		}

		ns2 := corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: randomString(),
				Labels: map[string]string{
					key:            value,
					randomString(): randomString(),
				},
			},
		}

		ns3 := corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: randomString(),
				Labels: map[string]string{
					randomString(): randomString(),
				},
			},
		}

		ns4 := corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: randomString(),
				Labels: map[string]string{
					key: randomString(),
				},
			},
		}

		Expect(k8sClient.Create(context.TODO(), &ns1)).To(Succeed())
		Expect(waitForObject(context.TODO(), k8sClient, &ns1)).To(Succeed())
		Expect(k8sClient.Create(context.TODO(), &ns2)).To(Succeed())
		Expect(waitForObject(context.TODO(), k8sClient, &ns2)).To(Succeed())
		Expect(k8sClient.Create(context.TODO(), &ns3)).To(Succeed())
		Expect(waitForObject(context.TODO(), k8sClient, &ns3)).To(Succeed())
		Expect(k8sClient.Create(context.TODO(), &ns4)).To(Succeed())
		Expect(waitForObject(context.TODO(), k8sClient, &ns4)).To(Succeed())

		resourceSelector := &appsv1alpha1.ResourceSelector{
			NamespaceSelector: fmt.Sprintf("%s=%s", key, value),
		}

		namespaces, err := executor.GetNamespaces(context.TODO(), resourceSelector, logr.Logger{})
		Expect(err).To(BeNil())
		Expect(len(namespaces)).To(Equal(2))
		Expect(namespaces).To(ContainElement(ns1.Name))
		Expect(namespaces).To(ContainElement(ns2.Name))
	})

	It("getNamespaces adds namespace only once", func() {
		// If resourceSelector.Namespace is defined and the same namespace
		// is also a match for resourceSelector.NamespaceSelector, namespace is present
		// only once
		key := randomString()
		value := randomString()

		ns1 := corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: randomString(),
				Labels: map[string]string{
					key:            value,
					randomString(): randomString(),
				},
			},
		}

		Expect(k8sClient.Create(context.TODO(), &ns1)).To(Succeed())
		Expect(waitForObject(context.TODO(), k8sClient, &ns1)).To(Succeed())

		// ns matches NamespaceSelector and it is also selected by Namespace
		resourceSelector := &appsv1alpha1.ResourceSelector{
			Namespace:         ns1.Name,
			NamespaceSelector: fmt.Sprintf("%s=%s", key, value),
		}

		namespaces, err := executor.GetNamespaces(context.TODO(), resourceSelector, logr.Logger{})
		Expect(err).To(BeNil())
		Expect(len(namespaces)).To(Equal(1))
		Expect(namespaces).To(ContainElement(ns1.Name))
	})

	It("getMatchingResources gets stale resources", func() {
		value := randomString()
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: ns.Name,
				Name:      randomString(),
				Labels: map[string]string{
					"foo": value,
				},
			},
		}

		Expect(k8sClient.Create(context.TODO(), secret)).To(Succeed())

		secret2 := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: ns.Name,
				Name:      randomString(),
				Labels: map[string]string{
					randomString(): randomString(),
				},
			},
		}

		Expect(k8sClient.Create(context.TODO(), secret2)).To(Succeed())

		secretWithLabel := `function evaluate()
   local hs = {}
   hs.matching = false
   if obj.metadata.labels ~= nil then
     for key, value in pairs(obj.metadata.labels) do
	   if key == "foo" then
	     hs.matching = true
	     break
	   end
	 end
   end
   return hs
   end
   `

		matchingResources := &appsv1alpha1.ResourceSelector{
			Kind:     kindSecret,
			Group:    "",
			Version:  apiVersionV1,
			Evaluate: secretWithLabel,
		}
		logger, err := zap.NewDevelopment()
		Expect(err).To(BeNil())
		resources, totalScanned, err := executor.GetMatchingResources(context.TODO(), matchingResources,
			zapr.NewLogger(logger))
		Expect(err).To(BeNil())
		Expect(resources).ToNot(BeNil())
		Expect(len(resources)).To(Equal(1))
		// totalScanned counts every Secret in the cluster (no namespace restriction on the
		// selector), so it can be larger than 2, but must at least cover secret and secret2.
		Expect(totalScanned).To(BeNumerically(">=", 2))
		Expect(resources[0].Resource.GetName()).To(Equal(secret.Name))
	})

	It("getMatchingResources evaluates using the events global when IncludeEvents is set", func() {
		sa := &corev1.ServiceAccount{
			ObjectMeta: metav1.ObjectMeta{Namespace: ns.Name, Name: randomString()},
		}
		Expect(k8sClient.Create(context.TODO(), sa)).To(Succeed())

		event := &corev1.Event{
			ObjectMeta: metav1.ObjectMeta{Namespace: ns.Name, Name: randomString()},
			InvolvedObject: corev1.ObjectReference{
				Kind: kindServiceAccount, APIVersion: apiVersionV1,
				Namespace: sa.Namespace, Name: sa.Name, UID: sa.UID,
			},
			Reason:        reasonFailedMount,
			Type:          corev1.EventTypeWarning,
			LastTimestamp: metav1.NewTime(time.Now()),
		}
		Expect(k8sClient.Create(context.TODO(), event)).To(Succeed())

		matchOnFailedMount := fmt.Sprintf(`function evaluate(obj)
   local hs = {}
   hs.matching = false
   for _, e in ipairs(events) do
     if e.reason == %q then
       hs.matching = true
     end
   end
   return hs
   end
   `, reasonFailedMount)

		resourceSelector := &appsv1alpha1.ResourceSelector{
			Kind:          kindServiceAccount,
			Group:         "",
			Version:       apiVersionV1,
			Namespace:     ns.Name,
			IncludeEvents: true,
			Evaluate:      matchOnFailedMount,
		}

		var resources []executor.ResourceResult
		Eventually(func() bool {
			var err error
			resources, _, err = executor.GetMatchingResources(context.TODO(), resourceSelector, logr.Logger{})
			return err == nil && len(resources) == 1
		}, timeout, pollingInterval).Should(BeTrue())
		Expect(resources[0].Resource.GetName()).To(Equal(sa.Name))
	})

	It("getMatchingResources ignores LogSource when the ResourceSelector does not target Pods", func() {
		sa := &corev1.ServiceAccount{
			ObjectMeta: metav1.ObjectMeta{Namespace: ns.Name, Name: randomString()},
		}
		Expect(k8sClient.Create(context.TODO(), sa)).To(Succeed())

		matchAlways := `function evaluate(obj)
   return {matching = true}
   end`

		resourceSelector := &appsv1alpha1.ResourceSelector{
			Kind:      kindServiceAccount,
			Group:     "",
			Version:   apiVersionV1,
			Namespace: ns.Name,
			LogSource: &appsv1alpha1.LogSource{},
			Evaluate:  matchAlways,
		}

		// LogSource is meaningless for a ServiceAccount selector; this must not
		// error, just proceed as if LogSource were unset.
		resources, _, err := executor.GetMatchingResources(context.TODO(), resourceSelector, logr.Logger{})
		Expect(err).ToNot(HaveOccurred())
		Expect(resources).To(HaveLen(1))
		Expect(resources[0].Resource.GetName()).To(Equal(sa.Name))
	})

	Context("resources marked as deleted", func() {
		var terminating *corev1.ConfigMap
		var live *corev1.ConfigMap

		BeforeEach(func() {
			// A finalizer nobody removes keeps the ConfigMap Terminating: it has a
			// deletionTimestamp but is still returned by the API server.
			terminating = &corev1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: ns.Name, Name: randomString(),
					Finalizers: []string{"example.com/block"},
				},
			}
			Expect(k8sClient.Create(context.TODO(), terminating)).To(Succeed())
			Expect(k8sClient.Delete(context.TODO(), terminating)).To(Succeed())

			live = &corev1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{Namespace: ns.Name, Name: randomString()},
			}
			Expect(k8sClient.Create(context.TODO(), live)).To(Succeed())
		})

		AfterEach(func() {
			Expect(k8sClient.Get(context.TODO(),
				types.NamespacedName{Namespace: terminating.Namespace, Name: terminating.Name}, terminating)).To(Succeed())
			terminating.Finalizers = nil
			Expect(k8sClient.Update(context.TODO(), terminating)).To(Succeed())
		})

		matchedNames := func(excludeDeleted *bool) []string {
			resourceSelector := &appsv1alpha1.ResourceSelector{
				Kind:           kindConfigMap,
				Group:          "",
				Version:        apiVersionV1,
				Namespace:      ns.Name,
				ExcludeDeleted: excludeDeleted,
				Evaluate:       "function evaluate(obj)\n  return {matching = true}\nend",
			}

			var names []string
			Eventually(func() bool {
				resources, _, err := executor.GetMatchingResources(context.TODO(), resourceSelector, logr.Logger{})
				if err != nil {
					return false
				}
				names = nil
				for i := range resources {
					names = append(names, resources[i].Resource.GetName())
				}
				// namespace also holds the ConfigMap Kubernetes adds to every namespace
				return len(names) >= 1
			}, timeout, pollingInterval).Should(BeTrue())
			return names
		}

		It("getMatchingResources skips them when ExcludeDeleted is not set", func() {
			names := matchedNames(nil)
			Expect(names).To(ContainElement(live.Name))
			Expect(names).ToNot(ContainElement(terminating.Name))
		})

		It("getMatchingResources skips them when ExcludeDeleted is true", func() {
			exclude := true
			names := matchedNames(&exclude)
			Expect(names).To(ContainElement(live.Name))
			Expect(names).ToNot(ContainElement(terminating.Name))
		})

		It("getMatchingResources includes them when ExcludeDeleted is false", func() {
			exclude := false
			names := matchedNames(&exclude)
			Expect(names).To(ContainElement(live.Name))
			Expect(names).To(ContainElement(terminating.Name))
		})
	})

	Context("skip annotation", func() {
		const evaluateAll = "function evaluate(obj)\n  return {matching = true}\nend"
		const skipValue = "true"

		createServiceAccount := func(annotations map[string]string) *corev1.ServiceAccount {
			sa := &corev1.ServiceAccount{
				ObjectMeta: metav1.ObjectMeta{Namespace: ns.Name, Name: randomString(), Annotations: annotations},
			}
			Expect(k8sClient.Create(context.TODO(), sa)).To(Succeed())
			return sa
		}

		matchedServiceAccounts := func() []string {
			resourceSelector := &appsv1alpha1.ResourceSelector{
				Kind:      kindServiceAccount,
				Group:     "",
				Version:   apiVersionV1,
				Namespace: ns.Name,
				Evaluate:  evaluateAll,
			}

			resources, _, err := executor.GetMatchingResources(context.TODO(), resourceSelector, logr.Logger{})
			Expect(err).ToNot(HaveOccurred())

			names := make([]string, 0, len(resources))
			for i := range resources {
				names = append(names, resources[i].Resource.GetName())
			}
			return names
		}

		It("getMatchingResources skips resources annotated with skip=true", func() {
			skipped := createServiceAccount(map[string]string{appsv1alpha1.SkipAnnotation: skipValue})
			plain := createServiceAccount(nil)

			names := matchedServiceAccounts()
			Expect(names).To(ContainElement(plain.Name))
			Expect(names).ToNot(ContainElement(skipped.Name))
		})

		It("getMatchingResources does not skip resources when the annotation value is not true", func() {
			falseValue := createServiceAccount(map[string]string{appsv1alpha1.SkipAnnotation: "false"})
			otherAnnotation := createServiceAccount(map[string]string{randomString(): skipValue})

			names := matchedServiceAccounts()
			Expect(names).To(ContainElement(falseValue.Name))
			Expect(names).To(ContainElement(otherAnnotation.Name))
		})
	})

	Context("suspended cleaner", func() {
		newDeleteCleaner := func(suspend bool) *appsv1alpha1.Cleaner {
			return &appsv1alpha1.Cleaner{
				ObjectMeta: metav1.ObjectMeta{Name: randomString()},
				Spec: appsv1alpha1.CleanerSpec{
					ResourcePolicySet: appsv1alpha1.ResourcePolicySet{
						ResourceSelectors: []appsv1alpha1.ResourceSelector{
							{
								Kind:      kindServiceAccount,
								Group:     "",
								Version:   apiVersionV1,
								Namespace: ns.Name,
								Evaluate:  "function evaluate(obj)\n  return {matching = obj.metadata.name == 'victim'}\nend",
							},
						},
					},
					Action:   appsv1alpha1.ActionDelete,
					Schedule: "0 0 * * *",
					Suspend:  suspend,
				},
			}
		}

		serviceAccountExists := func(name string) bool {
			err := k8sClient.Get(context.TODO(),
				types.NamespacedName{Namespace: ns.Name, Name: name}, &corev1.ServiceAccount{})
			return err == nil
		}

		It("processCleanerInstance does nothing when the cleaner is suspended", func() {
			victim := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: ns.Name, Name: "victim"}}
			Expect(k8sClient.Create(context.TODO(), victim)).To(Succeed())

			cleaner := newDeleteCleaner(true)
			Expect(k8sClient.Create(context.TODO(), cleaner)).To(Succeed())

			Expect(executor.ProcessCleanerInstance(context.TODO(), cleaner.Name, logr.Logger{})).To(Succeed())
			Expect(serviceAccountExists(victim.Name)).To(BeTrue())

			// Same cleaner, no longer suspended: the run goes through
			currentCleaner := &appsv1alpha1.Cleaner{}
			Expect(k8sClient.Get(context.TODO(), types.NamespacedName{Name: cleaner.Name}, currentCleaner)).To(Succeed())
			currentCleaner.Spec.Suspend = false
			Expect(k8sClient.Update(context.TODO(), currentCleaner)).To(Succeed())

			Expect(executor.ProcessCleanerInstance(context.TODO(), cleaner.Name, logr.Logger{})).To(Succeed())
			Eventually(func() bool {
				return serviceAccountExists(victim.Name)
			}, timeout, pollingInterval).Should(BeFalse())
		})
	})
})
