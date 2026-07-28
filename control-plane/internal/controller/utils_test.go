package controller

import (
	"k8s.io/utils/ptr"
	protoconfig "unibo-dslab-projects.github.io/dsddt/proto"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Utils", func() {
	Describe("Serialize config", func() {
		Context("With valid config", func() {
			It("Should return a string", func() {
				configBuilder := protoconfig.SourceConfiguration_builder{}
				configBuilder.Host = ptr.To("test")
				config := configBuilder.Build()
				res, err := SerializeForEnvVar(config)
				Expect(err).NotTo(HaveOccurred())
				Expect(res).To(Equal("CgR0ZXN0"))
			})
		})
	})
})
