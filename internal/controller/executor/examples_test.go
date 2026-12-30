/*
Copyright 2026. projectsveltos.io. All rights reserved.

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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/klog/v2/textlogger"

	"gianlucam76/k8s-cleaner/internal/controller/executor"
)

// The validate_* directories verify which resources an example Cleaner selects.
// These tests verify what those directories cannot express: the messages
// reported for each resource, and values that depend on the current time.

const (
	restartedAtAnnotation = "kubectl.kubernetes.io/restartedAt"

	namespaceStuckTerminatingDir = "./validate_resourceselector/namespace_stuck_terminating"
	staleHelmReleasesDir         = "./validate_aggregatedselection/stale_helm_release_secrets"
	orphanedRoleBindingsDir      = "./validate_aggregatedselection/orphaned_rolebindings"
	weeklyRolloutRestartDir      = "./validate_aggregatedselection/weekly_rollout_restart"
)

func selectResources(dirName string) map[string]executor.ResourceResult {
	logger := textlogger.NewLogger(textlogger.NewConfig())

	cleaner := getCleaner(dirName)
	resources := getResources(dirName, allResourceFileName)

	result, err := executor.AggregatedSelection(cleaner.Spec.ResourcePolicySet.AggregatedSelection,
		resources, logger)
	Expect(err).To(BeNil())

	selected := map[string]executor.ResourceResult{}
	for i := range result {
		selected[getKey(result[i].Resource)] = result[i]
	}
	return selected
}

var _ = Describe("Cleaner examples", Label("VERIFY_LUA"), func() {
	Context("namespaces stuck terminating", func() {
		It("reports what is blocking the deletion", func() {
			logger := textlogger.NewLogger(textlogger.NewConfig())
			cleaner := getCleaner(namespaceStuckTerminatingDir)
			namespace := getResource(namespaceStuckTerminatingDir, matchingFileName)

			selector := cleaner.Spec.ResourcePolicySet.ResourceSelectors[0]
			Expect(selector.ExcludeDeleted).To(HaveValue(BeFalse()))

			isMatch, message, err := executor.IsMatch(namespace, selector.Evaluate, nil, nil, nil, nil, logger)
			Expect(err).To(BeNil())
			Expect(isMatch).To(BeTrue())

			Expect(message).To(ContainSubstring("NamespaceContentRemaining"))
			Expect(message).To(ContainSubstring("widgets.example.com has 2 resource instances"))
			Expect(message).To(ContainSubstring("NamespaceFinalizersRemaining"))
			Expect(message).To(ContainSubstring("finalizers: kubernetes"))
			// Conditions that are not true are not blockers
			Expect(message).ToNot(ContainSubstring("NamespaceDeletionDiscoveryFailure"))
		})

		It("does not select a Namespace that is not being deleted", func() {
			logger := textlogger.NewLogger(textlogger.NewConfig())
			cleaner := getCleaner(namespaceStuckTerminatingDir)
			namespace := getResource(namespaceStuckTerminatingDir, matchingFileName)

			unstructured.RemoveNestedField(namespace.Object, "metadata", "deletionTimestamp")
			Expect(unstructured.SetNestedField(namespace.Object, "Active", "status", "phase")).To(Succeed())

			selector := cleaner.Spec.ResourcePolicySet.ResourceSelectors[0]
			isMatch, _, err := executor.IsMatch(namespace, selector.Evaluate, nil, nil, nil, nil, logger)
			Expect(err).To(BeNil())
			Expect(isMatch).To(BeFalse())
		})
	})

	Context("stale Helm release secrets", func() {
		It("reports the revision, the release and the newest revision", func() {
			selected := selectResources(staleHelmReleasesDir)
			Expect(selected).To(HaveLen(7))

			result, ok := selected["Secret:apps/sh.helm.release.v1.web.v1"]
			Expect(ok).To(BeTrue())
			Expect(result.Message).To(Equal("revision 1 of release apps/web (newest revision is 8)"))
		})

		It("never selects the deployed revision or a pending one, whatever their age", func() {
			selected := selectResources(staleHelmReleasesDir)

			Expect(selected).ToNot(HaveKey("Secret:apps/sh.helm.release.v1.legacy.v2"))
			Expect(selected).ToNot(HaveKey("Secret:apps/sh.helm.release.v1.job.v1"))
		})
	})

	Context("orphaned RoleBindings", func() {
		It("reports the ServiceAccounts that do not exist", func() {
			selected := selectResources(orphanedRoleBindingsDir)
			Expect(selected).To(HaveLen(3))

			result, ok := selected["RoleBinding:a/rb-orphaned-multiple"]
			Expect(ok).To(BeTrue())
			Expect(result.Message).To(ContainSubstring("a/sa-gone-1"))
			Expect(result.Message).To(ContainSubstring("b/sa-gone-2"))
		})
	})

	Context("weekly rollout restart", func() {
		It("sets the restartedAt annotation of the Pod template to the current time", func() {
			logger := textlogger.NewLogger(textlogger.NewConfig())
			cleaner := getCleaner(weeklyRolloutRestartDir)

			selected := selectResources(weeklyRolloutRestartDir)
			Expect(selected).To(HaveLen(5))

			// Cover a Pod template with no metadata, with annotations and with
			// no annotations, and a kind with no replicas field
			for _, key := range []string{
				"Deployment:a/template-without-metadata",
				"Deployment:a/never-restarted",
				"StatefulSet:a/database",
				"DaemonSet:a/agent",
			} {
				result, ok := selected[key]
				Expect(ok).To(BeTrue(), key)

				updated, err := executor.Transform(result.Resource, cleaner.Spec.Transform, logger)
				Expect(err).To(BeNil())

				annotations, found, err := unstructured.NestedStringMap(updated.Object,
					"spec", "template", "metadata", "annotations")
				Expect(err).To(BeNil())
				Expect(found).To(BeTrue(), key)

				restartedAt, err := time.Parse(time.RFC3339, annotations[restartedAtAnnotation])
				Expect(err).To(BeNil(), key)
				Expect(time.Since(restartedAt)).To(BeNumerically("<", time.Minute), key)
			}
		})

		It("keeps the other annotations of the Pod template", func() {
			logger := textlogger.NewLogger(textlogger.NewConfig())
			cleaner := getCleaner(weeklyRolloutRestartDir)

			selected := selectResources(weeklyRolloutRestartDir)
			result, ok := selected["StatefulSet:a/database"]
			Expect(ok).To(BeTrue())

			updated, err := executor.Transform(result.Resource, cleaner.Spec.Transform, logger)
			Expect(err).To(BeNil())

			annotations, _, err := unstructured.NestedStringMap(updated.Object,
				"spec", "template", "metadata", "annotations")
			Expect(err).To(BeNil())
			Expect(annotations).To(HaveKeyWithValue("prometheus.io/scrape", "true"))
		})

		It("is idempotent: a restarted resource is not selected again", func() {
			logger := textlogger.NewLogger(textlogger.NewConfig())
			cleaner := getCleaner(weeklyRolloutRestartDir)

			selected := selectResources(weeklyRolloutRestartDir)
			result, ok := selected["Deployment:a/never-restarted"]
			Expect(ok).To(BeTrue())

			updated, err := executor.Transform(result.Resource, cleaner.Spec.Transform, logger)
			Expect(err).To(BeNil())

			// Run the selection again, on the resource Cleaner just updated
			secondRun, err := executor.AggregatedSelection(cleaner.Spec.ResourcePolicySet.AggregatedSelection,
				[]executor.ResourceResult{{Resource: updated}}, logger)
			Expect(err).To(BeNil())
			Expect(secondRun).To(BeEmpty())
		})
	})
})
