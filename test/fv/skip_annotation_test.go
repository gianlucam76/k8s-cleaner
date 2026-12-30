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

var _ = Describe("Skip annotation", func() {
	const namePrefix = "skip-"

	It("Resources annotated with skip=true are left alone by Delete", Label("FV"), func() {
		ns := namePrefix + randomString()
		Expect(k8sClient.Create(context.TODO(),
			&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})).To(Succeed())

		key := randomString()
		value := randomString()

		newServiceAccount := func(annotations map[string]string) *corev1.ServiceAccount {
			serviceAccount := &corev1.ServiceAccount{
				ObjectMeta: metav1.ObjectMeta{
					Name:        namePrefix + randomString(),
					Namespace:   ns,
					Labels:      map[string]string{key: value},
					Annotations: annotations,
				},
			}
			By(fmt.Sprintf("creating serviceAccount %s", serviceAccount.Name))
			Expect(k8sClient.Create(context.TODO(), serviceAccount)).To(Succeed())
			return serviceAccount
		}

		// All three match the Cleaner's Lua. Only the first one opts out.
		skipped := newServiceAccount(map[string]string{appsv1alpha1.SkipAnnotation: "true"})
		notSkipped := newServiceAccount(map[string]string{appsv1alpha1.SkipAnnotation: "false"})
		plain := newServiceAccount(nil)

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
			},
		}
		By(fmt.Sprintf("creating cleaner %s", cleaner.Name))
		Expect(k8sClient.Create(context.TODO(), cleaner)).To(Succeed())

		isDeleted := func(serviceAccount *corev1.ServiceAccount) bool {
			err := k8sClient.Get(context.TODO(),
				types.NamespacedName{Namespace: ns, Name: serviceAccount.Name}, &corev1.ServiceAccount{})
			return apierrors.IsNotFound(err)
		}

		By("verifying the ServiceAccounts that did not opt out are deleted")
		Eventually(func() bool {
			return isDeleted(plain) && isDeleted(notSkipped)
		}, timeout, pollingInterval).Should(BeTrue())

		By("verifying the annotated ServiceAccount is still there")
		Expect(isDeleted(skipped)).To(BeFalse())

		deleteCleaner(cleaner.Name)
		deleteNamespace(ns)
	})
})
