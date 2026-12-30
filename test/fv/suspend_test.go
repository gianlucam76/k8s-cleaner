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

package fv_test

import (
	"context"
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	appsv1alpha1 "gianlucam76/k8s-cleaner/api/v1alpha1"
)

var _ = Describe("Suspend", func() {
	const namePrefix = "suspend-"

	It("A suspended Cleaner takes no action until it is resumed", Label("FV"), func() {
		ns := namePrefix + randomString()
		Expect(k8sClient.Create(context.TODO(),
			&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})).To(Succeed())

		key := randomString()
		value := randomString()

		serviceAccount := &corev1.ServiceAccount{
			ObjectMeta: metav1.ObjectMeta{
				Name:      namePrefix + randomString(),
				Namespace: ns,
				Labels:    map[string]string{key: value},
			},
		}
		By(fmt.Sprintf("creating serviceAccount %s", serviceAccount.Name))
		Expect(k8sClient.Create(context.TODO(), serviceAccount)).To(Succeed())

		// The schedule fires every minute so, were Suspend ignored, the
		// ServiceAccount would be deleted within the observation window below.
		cleaner := &appsv1alpha1.Cleaner{
			ObjectMeta: metav1.ObjectMeta{Name: randomString()},
			Spec: appsv1alpha1.CleanerSpec{
				ResourcePolicySet: appsv1alpha1.ResourcePolicySet{
					ResourceSelectors: []appsv1alpha1.ResourceSelector{
						{
							Kind:      kindServiceAccount,
							Group:     "",
							Version:   apiVersionV1,
							Namespace: ns,
							Evaluate:  fmt.Sprintf(evaluateServiceAccounts, key, value),
						},
					},
				},
				Action:   appsv1alpha1.ActionDelete,
				Schedule: everyMinuteSchedule,
				Suspend:  true,
			},
		}
		By(fmt.Sprintf("creating suspended cleaner %s", cleaner.Name))
		Expect(k8sClient.Create(context.TODO(), cleaner)).To(Succeed())

		By("verifying the ServiceAccount survives more than one scheduled run")
		const observationWindow = "150s"
		Consistently(func() error {
			return k8sClient.Get(context.TODO(),
				types.NamespacedName{Namespace: ns, Name: serviceAccount.Name}, &corev1.ServiceAccount{})
		}, observationWindow, pollingInterval).Should(Succeed())

		currentCleaner := &appsv1alpha1.Cleaner{}
		Expect(k8sClient.Get(context.TODO(), types.NamespacedName{Name: cleaner.Name}, currentCleaner)).To(Succeed())
		Expect(currentCleaner.Status.NextScheduleTime).To(BeNil())
		Expect(currentCleaner.Status.LastRunTime).To(BeNil())

		By("resuming the cleaner")
		Eventually(func() error {
			if err := k8sClient.Get(context.TODO(), types.NamespacedName{Name: cleaner.Name}, currentCleaner); err != nil {
				return err
			}
			currentCleaner.Spec.Suspend = false
			return k8sClient.Update(context.TODO(), currentCleaner)
		}, timeout, pollingInterval).Should(Succeed())

		By("verifying the ServiceAccount is deleted by the next scheduled run")
		Eventually(func() bool {
			err := k8sClient.Get(context.TODO(),
				types.NamespacedName{Namespace: ns, Name: serviceAccount.Name}, &corev1.ServiceAccount{})
			return apierrors.IsNotFound(err)
		}, timeout, pollingInterval).Should(BeTrue())

		deleteCleaner(cleaner.Name)
		deleteNamespace(ns)
	})
})
