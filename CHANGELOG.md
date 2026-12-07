## [3.7.1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v3.7.0...v3.7.1) (2026-12-07)

### :repeat: CI

* 📌 repin buildah to v1.43.5 in the release-tools image tasks ([8f9c42d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8f9c42d982806d2be28c407b46cb916699e583fb)), closes [#758](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/758) [#779](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/779) [#808](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/808)

## [3.7.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v3.6.0...v3.7.0) (2026-12-07)

### :sparkles: Features

* **tools:** annotate the Actions secrets tools and settle the review's classification calls ([fff32f0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/fff32f0364ae162154686df99555cda71dd60dcf)), closes [#605](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/605)
* **tools:** annotate the tools added in 3.5.0 and 3.6.0 ([1aa2472](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1aa2472b4c8ea78bee8673dec4a195865efa9b35))
* **tools:** classify change_files per the annotation rubric ([d47fb95](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d47fb952587dbb43b8ae91ad4929eb4f49372de9)), closes [#628](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/628)
* **tools:** declare accurate MCP annotations and titles on every tool ([6b460a5](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6b460a5149a5d12099dcec8c7d523823c63188b7))

### :bug: Fixes

* **deps:** update module github.com/hashicorp/go-version to v1.9.0 ([312e89e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/312e89ef41bf4951176c1811d5a8b274d27b62f2))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.5.0 ([c031640](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c0316409fcd1fb46121826d1ca88425ef14b03b4))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.5.1 ([7c7091f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7c7091fa4c18257bab3d189814e2f6d6f8f5f119))
* **deps:** update module github.com/mark3labs/mcp-go to v1.7.0 ([c16fa03](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c16fa03535bb0b3d4cfe81a6ed00ede4f0a8b7dc))
* **deps:** update module github.com/mark3labs/mcp-go to v1.8.0 ([b487b8c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b487b8cb0b3de09e53516a3ed3339f5a3743d694))
* **tools:** 🐛 mark the removal tools destructive ([f87dbec](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f87dbec128b9420fc4aa74cad55ea25b75cf0774)), closes [#633](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/633) [#633](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/633) [#793](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/793)

### :white_check_mark: Tests

* **tools:** pin wantMutatingIdempotent to the mutating golden list ([105f618](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/105f618b653ac7526fe96018924b7a28c7f90015))

### :repeat: Chore

* **deps:** update quay.io/buildah/stable:v1.46.1 docker digest to c3d8e60 ([bff7cdf](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/bff7cdf5a74c449969990b641b4e41de27d2af83))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 082e60c ([2bc5c5e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2bc5c5ed148e4dd4cfdec5adef03fa46015bc57c))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 25c0df4 ([73491c9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/73491c913a80b42b3a87f7213034911d8cc2a542))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 6e28c6b ([614222f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/614222f2e4a8e9623208645a7a9b06ad946ce7f6))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to b89211e ([6d5e06b](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6d5e06b54a8795c62dbfd3d2a0ec91018279f6c8))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to c1ca8c9 ([61fcd93](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/61fcd93297ab0baef7665997b5609cded294eb02))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 17a736b ([0402f44](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0402f440247099c14cff6df308431bd599b2443a))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 3012987 ([c6f1b4d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c6f1b4db958c7c9cc789c38d555d27679f76b48f))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 3676bcd ([50c492b](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/50c492b4a209e40f5e8d0beefa5a249a8ddb8cb1))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 36a641f ([eb3d904](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/eb3d904938ff2f1df98edf73746dff14a0f8b965))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 411b34d ([26ecd88](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/26ecd88a174dd762e25bfd1b72e187df24db2fc5))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 82bf3a9 ([26ce5d4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/26ce5d4937e68fea54321d189320452103e541e9))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 8c1ce6e ([d909986](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d9099862eb4910c75a1b899956f8ce2411b55a33))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to a4e36e8 ([4ec3622](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4ec362255a2f004fd1732ab283c2a20a1834e577))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to c9efaab ([991e1d1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/991e1d1e3e0158427274ef69c2c6c97656494916))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to e053097 ([796b59f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/796b59f6baf0144b74a3d218f3f748fc3ad54e32))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to e3485a6 ([e0bde52](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e0bde52f08d8f6913555d3b8bac8ac7c143f8623))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to e908fdb ([1aaa3cd](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1aaa3cd32eb4bdc1ff8c56aa3b95e9fb86b722f0))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to f110196 ([6007ef6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6007ef64fa31794549b14bd139e2890eeb90f0ab))

## [3.6.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v3.5.0...v3.6.0) (2026-11-26)

### :sparkles: Features

* **packages:** link and unlink a package to a repository ([21a84a0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/21a84a032cae1c2a766b8f966d677b08865286a4))

### :bug: Fixes

* address review of the sign-in-required startup ([#730](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/730)) ([82eeb77](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/82eeb77b7cdfa0cbacad075eb424bd3d36dbb152))
* **forgejo:** refuse a client certificate that is not valid yet at startup ([e5ced5b](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e5ced5b4defaf8032fb8efb97bc82e31fc541799)), closes [#756](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/756) [#755](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/755)
* start against a Forgejo instance that requires sign-in ([949227c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/949227ce14f9c821d0eb07845643ea9dbda22bad)), closes [#729](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/729)

### :memo: Documentation

* 📝 record cosign v3.1.6 in release-tools VERSIONS.md ([2071d6b](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2071d6b2a74f563cdf3089f0aec6cba20cf90a9d)), closes [#771](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/771)
* 📝 sync release-tools VERSIONS.md with the Containerfile pins ([8439593](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/843959300cae670abe6a142e328665cbdce842ce)), closes [#769](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/769)
* describe startup against a sign-in-only Forgejo and -forgejo-version ([d13651f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d13651fb76c7074f23414050ba8324c0b091241c)), closes [#729](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/729)
* document the RequestURI and ServeMux traps in escaping tests ([926c428](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/926c42840893988e2ff2645184403ba376e41614)), closes [#500](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/500)
* **openspec:** propose package link and unlink ([9257891](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9257891ac0c57aecaa8cf24b03bcf78ad04c45b2))
* **openspec:** propose signin-required-forgejo ([296aad7](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/296aad74adf1c0f5c7b16d447260e3dd31e702f6)), closes [#729](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/729)
* package link tools and demo ([5ecda3f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5ecda3f91bbc116736d0671fd3d544f44e8d3814))
* **packages:** capture the link demo live on Forgejo 17.0.2 ([d3632c4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d3632c4be08169cde89b7c5b4be46dc5b762d4cb))

### :white_check_mark: Tests

* probe the swagger fallback over mutual TLS ([e86e124](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e86e1241370590a78f53aab38da6c875ff05db4e)), closes [#725](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/725)

### :repeat: CI

* 💚 deepen the PR head before checking commit titles ([e72b99e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e72b99e775c3b8de5b8c4cf74aea78c3771a57cc)), closes [#670](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/670) [#629](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/629)
* 📌 pin buildah to v1.43.5 in the release-tools image tasks ([23d510e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/23d510e577ae5a8a8e6530be778bc25a33a0d71c))

### :repeat: Chore

* archive package-link ([8fd63bc](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8fd63bc49591c76e1794be4663d8f63ba0c5acf7))
* **deps:** update dependency sigstore/cosign to v3.1.5 ([2bc08bf](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2bc08bf6a9b87d32795a06545279f9806d4cb38b))
* **deps:** update dependency sigstore/cosign to v3.1.6 ([95158e7](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/95158e730599d62b2b490a3bcb6bffd6fdfc48f5))
* **deps:** update quay.io/buildah/stable docker tag to v1.46.1 ([172e4b1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/172e4b19f287859361e038f8271fbbe797d59ab5))
* **deps:** update quay.io/buildah/stable:v1.46.1 docker digest to a3de0b5 ([69611ff](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/69611ff1c884221b23aa3ddf8b0274baa1bfa37e))
* **deps:** update quay.io/buildah/stable:v1.46.1 docker digest to c252a31 ([b4174ff](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b4174fff43543039450a82c5ab03ceb47ea214df))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 3353904 ([25bc1e1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/25bc1e1b9c4094604f488f371a0b45b79ddf815d))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to fe49c1e ([e387b29](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e387b29cb6255d390f5321238493de4a2eb7bae1))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 246cf9c ([0b270d0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0b270d00cceec09d9eae3b22d121ec5914b5cc01))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 2f8d4b3 ([fe778b5](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/fe778b5e0269d9bbce695f5e3df0e0718dc9eccd))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 720e268 ([810ff9e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/810ff9eb5fac0688df9db00d4d8f38234ddd0b14))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 9f44138 ([48ab3e8](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/48ab3e813fa2eefaf6671f0f125abcb67311279e))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to af27111 ([c3d9189](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c3d9189a6104629bb5fcf03c8d7f631c6470a82c))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to fbda982 ([4c346a1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4c346a129221d9b50d8df17669d39b11f5bdf889))

## [3.5.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v3.4.1...v3.5.0) (2026-11-21)

### :sparkles: Features

* **actions:** add action variable tools ([eb797e6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/eb797e634b5c499c7871d9d37608216a81b27c52))
* **forgejo:** add a client certificate and CA for connections to Forgejo ([683eae5](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/683eae519f512f0b23993894d675f67d5b2e3810)), closes [#232](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/232) [#232](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/232)
* **issue:** add create/get/edit/delete milestone tools ([296e560](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/296e5600fd6d18e10993989a53927a17728e43fe))

### :bug: Fixes

* **deps:** update dependency @fission-ai/openspec to v1.17.0 ([d47f362](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d47f36230aaca8d4929b54ef935d4669bb013aa9))
* **deps:** update module github.com/mark3labs/mcp-go to v1.6.0 ([0a9b8b3](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0a9b8b3f2b932630463aa9f51c573f757a81a3f2))
* **issue:** address review feedback on milestone tools ([ed59d2e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ed59d2e47b0695c380a6bd4c816681f25baaa8ab))

### :memo: Documentation

* document action variable tools ([3c9b8a7](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3c9b8a70665ae710bb8b550b8b403ea48e7b51da))
* **openspec:** propose action variables ([90357d5](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/90357d5d0ab6fae0f5262ed8d1aa2f48cceffe8f))
* **openspec:** propose forgejo-client-tls ([495cd69](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/495cd69c4e3824dd4a9c2b18de85b9d04e0bfb2e)), closes [#232](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/232)

### :white_check_mark: Tests

* **actions:** assert variable update body and list bounds ([ce5a3ab](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ce5a3ab5ad220561a189cbd1629fff481a6de3d0))

### :repeat: CI

* 🚀 run on-pull-request on every PR, including docs-only ones ([b92f640](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b92f64067924ff010cff3b014623684d58c17038)), closes [#180](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/180) [#733](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/733)

### :repeat: Chore

* archive action-variables ([775bc1b](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/775bc1bd2c5acf2324efda14fac00017b7dac64e))
* **deps:** update module golang.org/x/crypto to v0.59.0 [security] ([ace4869](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ace48694cbf9d8157662b5f8065dd5c209b35605))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 81280d7 ([a2cc133](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a2cc133085a8c7709d594489ee791e2a10a189e1))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to fd005a4 ([eb6164f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/eb6164fc15c1b95f84cf1632eddaf66cccabd3e9))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to ff1561e ([26232d1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/26232d1d011df190393148b1acf3ffd3b468d1f1))
* **deps:** update quay.io/hummingbird/go docker tag to v1.27.4 ([dcc40b9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/dcc40b90f2d9ef407a8afd457fbfd152810600b8))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 220e56a ([0f30aa7](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0f30aa7babb94095669d1e3397b81492d24a8ade))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 38fb765 ([22d380d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/22d380d16c3c825179487e77bc63a36a35ed80a4))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 61757cb ([5890137](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5890137637eb48c553562f35292f7d328f10d6e6))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 666260c ([e64e8e2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e64e8e2b42fb53a116860990fc779e7cd554ace1))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 6747452 ([bc4d722](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/bc4d7225766ad374e9f085ed4b3f875f66b511d8))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to c7df57a ([5cd8fce](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5cd8fcee1365bcf1bf69f4b29c09190abb3aa12d))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to 09ef9cd ([02bcef0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/02bcef0bd95d29cc8c72cb2acd752866d0776a56))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to d13bab8 ([1c03a9f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1c03a9f938d31303602027a43a6a472d577117f3))
* **deps:** update quay.io/hummingbird/go:1.27.4-builder docker digest to f29fc83 ([8108d63](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8108d63e037d18fa9bdba8136888e647d9ac272c))
* **deps:** update registry.access.redhat.com/hi/go:1.26.10-builder docker digest to 8534a92 ([639acce](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/639acce4ca4660dd95a992976a827906767726c5))

## [3.4.1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v3.4.0...v3.4.1) (2026-11-08)

### :bug: Fixes

* 🐛 skip openspec-validate on a different openspec than CI's ([5fb29a6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5fb29a629a9570f952918fe3fa07eaaaf778259d))
* **security:** 🔒️ keep the Forgejo token on the configured instance ([39405f2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/39405f25728128b0d9e033d36b78fd2a36512eea))

## [3.4.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v3.3.0...v3.4.0) (2026-11-07)

### :sparkles: Features

* **auth:** report a credential Forgejo rejects as an auth failure ([55fb193](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/55fb193a05271102d51c60ce2f0fce788f5a9f7a)), closes [#701](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/701)

### :bug: Fixes

* 🐛 refuse redirects that turn a write into a read ([2df0426](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2df0426b25413b7db43508ebdb9b4ba22537d219))
* 🐛 report the latest status per context in the status resource ([fdfc5a3](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/fdfc5a34b86136d67efc0e5d12a4c0d852574715))
* 🐛 report why merge_pull_request was refused ([79cda9f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/79cda9f712780de9f24fa99f1f59afce6afba548))
* **auth:** use -32004 for a rejected credential ([f54c9bc](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f54c9bc504a19073bc646b1104c1b7967355687f))
* **deps:** update dependency @fission-ai/openspec to v1.14.3 ([3700da4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3700da472abc116b8f36fa5dafdd2bb491b1cab7))
* **deps:** update dependency @fission-ai/openspec to v1.16.0 ([7f81ade](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7f81adeafdcfbae6699bb5b2477af7395921ea73))
* **deps:** update module github.com/lestrrat-go/jwx/v3 to v3.4.0 ([e0da9df](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e0da9df23f940b067e3c770f2111f5d84cd57bca))
* **deps:** update module github.com/mark3labs/mcp-go to v1.3.0 ([536ec2f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/536ec2f54a0585deeb923ef169fe8fff3a985d3a))
* **deps:** update module github.com/mark3labs/mcp-go to v1.4.0 ([be7a16f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/be7a16fb83bda1852ea65a5d701847efdcc81962))
* **deps:** update module github.com/mark3labs/mcp-go to v1.5.0 ([062f916](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/062f916efebba912a93119a634dc3eba05ac7eb3))
* **forgejo:** keep a rejected token out of errors and the log ([0a83c51](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0a83c513ec6369148268fbd4022469d9ee218b8f)), closes [#683](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/683)
* **issue:** 🐛 page label catalogue past Forgejo's server-side page cap ([fa1b80d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/fa1b80d0efe6a28d0900b1acc44c3c62fe746be5))
* **issue:** 🐛 resolve numeric label IDs past the catalogue cap ([82f8a9e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/82f8a9e4c0a1b995d009306ce0bfa90a819c814c)), closes [#635](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/635)
* **resource:** 🐛 classify resource errors by HTTP status, not digits in the message ([1c3ebda](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1c3ebda0bbac564a43deef459c835f71f7de93c5)), closes [#724](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/724)
* send a heartbeat on idle notification streams ([865e86c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/865e86c6a99c5c5c1bad629a6476e87a89faacac))

### :memo: Documentation

* **actions:** mark the run and artifact tools as Forgejo v16+ ([39de2ae](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/39de2ae63516ba1c755c707404232791ccd65984)), closes [#378](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/378) [#710](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/710)
* describe how a rejected token is reported ([05260bc](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/05260bc90aa3e1d02c9f4d30ec37b5f792577144))
* **openspec:** archive forge-credential-rejection ([88d9558](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/88d9558f25922997312b33712278931ff7d78505)), closes [#701](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/701) [#712](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/712)
* **openspec:** propose forge-credential-rejection ([6354b5c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6354b5ca3fac2420e904fac11e13deec41462141)), closes [#701](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/701)
* **openspec:** record the live check and CI run for forge-credential-rejection ([91c3878](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/91c3878869ee98207f16dd149f37166729e7cc8a))

### :repeat: CI

* 🚀 run go-ci on Go 1.27 with golangci-lint v2.15.0 ([47c837a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/47c837a66fc6a2ad6320532c9b32fb2ea25211c8)), closes [#711](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/711) [#711](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/711)

### :repeat: Chore

* **deps:** update dependency sigstore/cosign to v3.1.4 ([92376d7](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/92376d7531219fbd73e82084ec3ae9791753edbb))
* **deps:** update module golang.org/x/net to v0.62.0 [security] ([d659b1a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d659b1a1a013cfd253439e33e65e423925c323d7))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 12ebc44 ([79814ad](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/79814adbbcb2fbe86101fe719c0366abbc1d9a5e))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 1abbb3f ([b393a39](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b393a39817243c2e7325658d2b06500843e457f5))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 1dc3435 ([ec1b046](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ec1b046734cc1cb393106b50d621acc706c3f235))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 2931ed4 ([215dfaa](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/215dfaa55fae2f39f9717b9a7399099fb931bf4b))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 329ff8f ([1df48a9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1df48a95befe666abd25654226164c45cd0e5565))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 4163796 ([870a9fa](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/870a9fa76c57a0cdd142870ccb79447ab6fe6dc6))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 6cb7b24 ([4871ad6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4871ad68d582b908673f36d903c431cb7b2abc9e))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 756485a ([4327e6e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4327e6e8ae88b4866a21f3430fb1a4ca28a6c31b))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 9ba6530 ([5288357](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/528835784a4540f24db84c6bb540cae8714117c6))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to cefdad6 ([c989e1c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c989e1c7071434138366a56667f3b70ca9785489))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to d12d8ce ([7e1940a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7e1940a2b9f56c60bb65cae1be32e0619dd91e7d))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to dde95dd ([d65185a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d65185ad36aa8b716141418921dea5e7f67a5e0f))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to e4b8f4c ([9abf291](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9abf291908a01e6ef45737d4acb2badec9ab9e70))
* **deps:** update quay.io/hummingbird/go docker tag to v1.27.3 ([b3e3da8](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b3e3da88dc2a734eb1d0ecd0d50e87a8c7402592))
* **deps:** update quay.io/hummingbird/go:1.27.2-builder docker digest to 1160649 ([50716a3](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/50716a3ebc1c5872f4a908e739da70405ec11d36))
* **deps:** update quay.io/hummingbird/go:1.27.2-builder docker digest to 780d920 ([d4d0462](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d4d0462503dc8eb58d1843b572e586c1192240df))
* **deps:** update quay.io/hummingbird/go:1.27.2-builder docker digest to af6cb1d ([ddf1f63](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ddf1f63146ea70363c3432c3eac2de7ac8331bc1))
* **deps:** update quay.io/hummingbird/go:1.27.2-builder docker digest to bdf93cd ([451d68c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/451d68c9779b49a2e65d294007c6b08aecf1a10b))
* **deps:** update quay.io/hummingbird/go:1.27.2-builder docker digest to c928ea1 ([0deebeb](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0deebebdd8bf8c302d459a6bff299cfc01ffa80a))
* **deps:** update quay.io/hummingbird/go:1.27.2-builder docker digest to e6e1288 ([20ef835](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/20ef835a0de55d22fe91c768328c785b64e58f3c))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 0aa8597 ([4863167](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4863167b04ca9d13e627363cfe761c5ec50aa053))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 1d05b0d ([63a016f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/63a016f1fdf3efb7cea015d44bb78af7ec8972f2))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 1d1d93a ([802908d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/802908d4d1e18121405336d89d87e3dc70bdf074))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 2ccddb0 ([f011ebf](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f011ebf44cbd453a59781a52642103b7332df6ab))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 41fb486 ([65ddf4a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/65ddf4a44297e5e9e0f2aad2d242e39efda3f7e7))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 4d08575 ([dee53c3](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/dee53c3279c458ae950aa15191e1260028815a52))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 4df53fb ([816b9ce](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/816b9ce26da668c664a580471b3e446f082b9700))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 4f95b13 ([d2e8bde](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d2e8bdebaf9bdb5c1d35aa56cf8207be540f1e1e))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 548239b ([5316345](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/531634520500f782e3cba451780065d899ffbeb3))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 6958d0c ([fc7aeff](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/fc7aefff18560e0e4fa6b83a0e08a9d08d163950))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 69ede11 ([47e92cc](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/47e92cc1ef9063778165dccc2445bd9f9169eaa5))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 6d191e5 ([b42db34](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b42db3407727a9f682ee2354c3076b0cc4694c7c))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 6fe9ce4 ([4e9bdfa](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4e9bdfaaaddfe6cd5f096a09967c7e615e167c47))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 9815203 ([e69d812](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e69d812c34bee654f90261ed7fe22cfc1e98083a))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to 9a24b13 ([6cb7b9d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6cb7b9d502ee7087af670c9a8a5f304b8f4596ff))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to cc92819 ([66e1268](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/66e1268276a272f8b4926802afd25be225fd5322))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to d625ad0 ([134a9c0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/134a9c055bd39b24d91f7fa311c3458836c0fa2b))
* **deps:** update quay.io/hummingbird/go:1.27.3-builder docker digest to f70021e ([9ffe1cc](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9ffe1ccd605c1433d7499735fb21b0f8df41b8e8))
* **deps:** update registry.access.redhat.com/hi/go docker tag to v1.26.10 ([594c38e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/594c38e9b6cba0430eeb93783e171b4d57065f0b))
* **deps:** update registry.access.redhat.com/hi/go:1.26.10-builder docker digest to 784cc95 ([ac58a61](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ac58a61fc3ee3baa16751dc538feb2bec3dd6e7d))

## [3.3.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v3.2.0...v3.3.0) (2026-10-10)

### :sparkles: Features

* add repo/org Actions secrets tools (list/create-or-update/delete) ([ea50e46](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ea50e46c402c17d8dab168528d5732a76f0bddd0))
* **label:** exclusive and archived on create, edit, and read ([7395e13](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7395e1377636d2eb1fcc39b8a1916e69ce646fdc))
* **repo:** add atomic binary-safe file writes ([66dc480](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/66dc48016ff118f1b41c81c3277034558fef3769))

### :bug: Fixes

* 🚨 replace deprecated ReverseProxy.Director with Rewrite in test ([d7e4b1c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d7e4b1cb66ca074b2a261e7e5c2dce62a93e2816))
* **actions:** 🐛 show run number alongside the database run ID ([12fd6ee](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/12fd6eea81737b6b61e3d5e0b8789d23c1561a64))
* **actions:** omit run number suffix when it is zero ([7ab1b11](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7ab1b11a1969d74f7e0c7269417dffc204e5506a))
* **deps:** update module github.com/mark3labs/mcp-go to v1.1.0 ([ad9ae80](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ad9ae8017214ad0374c3fcf5bc56be105a32e79c))
* **deps:** update module github.com/mark3labs/mcp-go to v1.1.1 ([9c7c683](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9c7c6839be580464d43dd40e48ee122c7d384ce0))
* **deps:** update module github.com/mark3labs/mcp-go to v1.2.0 ([bbb2c66](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/bbb2c66e558ae7cf9c50947272e89dd21135a3f0))
* **deps:** update module github.com/mark3labs/mcp-go to v1.2.1 ([3f4347c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3f4347cbd1abd0dcf142b69b77cce0c1465ccb9b))
* **issue:** catalogue labels through fetchRepoLabels ([cbd006f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/cbd006fdafb484b69a15827c4f970aef5b7363f2))
* **label:** convert DTO to resource payload ([b8b0f83](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b8b0f83ef6aa93cbc34c9cd44deaaa97a316be09))

### :memo: Documentation

* 📝 credit new code contributors in the README ([da7c39e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/da7c39eb3ac030ff8c8f2a0a4215478c77ae3794)), closes [#335](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/335) [#379](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/379) [#378](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/378) [#605](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/605) [#592](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/592) [#633](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/633) [#628](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/628) [#629](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/629)
* add README rows for the new Actions secrets tools ([37532df](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/37532df50cc750a03faf87e71cf3ce18af5742d8))
* exclusive and archived on label tools and demo ([598c583](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/598c583fe326e25a8a0a310a6643f1eaaf604418))
* mark example run ID as an example ([4e27677](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4e276770f96dfc8fcceaa54fddc37ba54b0adbd2))
* **openspec:** propose exclusive and archived on labels ([1296ac8](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1296ac853b20ad1cb9d629c12ee4be469db82ba2))

### :repeat: CI

* 🚀 bump go-ci GO_IMAGE to golang:1.26 to match go.mod ([7f07cc4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7f07cc4aa51f90540974c645a6a64c4e5d8ce52a))

### :repeat: Chore

* archive label-exclusive ([1f2a404](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1f2a40436fd3a01ea7593a181810ff12e023c623))
* **deps:** update git.b4mad.industries/agentic-forges/release-tools docker tag to v1.1.0 ([bb8b5e4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/bb8b5e4daa9a72c7bdf3fd4fae47eb8f4155f7e3))
* **deps:** update git.b4mad.industries/agentic-forges/release-tools docker tag to v1.2.0 ([6b359ee](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6b359eec55499ef6497d6ce26cca844c2b2a77ea))
* **deps:** update module golang.org/x/crypto to v0.56.0 [security] ([823b416](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/823b416d6158f5141fa067530e242e05c03f05c4))
* **deps:** update module golang.org/x/net to v0.60.0 [security] ([cbbd5f3](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/cbbd5f366c32732786f9d3aee657ef63b459687f))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 06f9082 ([e95b19f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e95b19fd65f5faa282b189272d39b6ba2053b127))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 4730fe5 ([2a927f6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2a927f6364cb6e8850412c39909599906a3fbe75))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 959fb8a ([ba8823a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ba8823adde37c343cd529fffd1a00ab6d040292f))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 9671a76 ([8ee5ad5](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8ee5ad5093b220f5e693cbab3c2ea09f0108ea94))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to b3e95d0 ([ad08667](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ad0866728b6dd71bc0f8cdf1ebec9d8a8086c95c))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to dbe63cc ([cc0efcb](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/cc0efcba1e816b131d1fa84fba52bb608277b34c))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to ea4830e ([250e8cc](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/250e8cc76567ff956bb6f3f6317af7197158362b))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to fa72c31 ([87fc535](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/87fc535d5e4c0a63ebe9996fa2933d6f2a380ad7))
* **deps:** update quay.io/hummingbird/go docker tag to v1.27.1 ([7ed6ac0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7ed6ac0f5d0a223e4cf8cf0eb455dc3dae3816c4))
* **deps:** update quay.io/hummingbird/go docker tag to v1.27.2 ([993e142](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/993e142160a3ce681a2606d9613fdc1349df5fd1))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to 3849756 ([bbcb96a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/bbcb96a2824d34c05d5eaabefebf9964c3ea88d0))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to 00345dd ([e2ed3cd](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e2ed3cd4ac11b735372c91be6db9da1a8d09c25c))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to 0682509 ([e038a7e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e038a7ead28bcddddbfe68c359fbcbd288113f53))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to 17eeb8a ([400f8d3](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/400f8d3ed0a726299f7ce032d4214c74a822a427))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to 1a46b13 ([a0713b4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a0713b425eeff87dfc4844298ad21cbde3f7906f))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to 1e82c98 ([0457502](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0457502e58c9188566c5ec47ab5c7cb444db814a))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to 2828ddf ([d2a5b5d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d2a5b5defe849e0f8eb8fac13739402328e0419d))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to 2b7b566 ([5d33fc5](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5d33fc5223a4438614c6619e8c52d47c90fde37c))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to 70f77fe ([8e401d2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8e401d25025fd2045987df23e8db3073f40a7d49))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to 80e89be ([e4f778a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e4f778a089955fef47eabf1d5941d75bb416eb90))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to a4d75f2 ([b3a84dc](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b3a84dcab48d313907837ad24acc4ffefcf22c70))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to d025e07 ([b685b6d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b685b6d52f810b9bb94b83d755fd4ae55b765c97))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to ebc0a02 ([780e94a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/780e94a7a112555c3d45a802f4a050f1b77f647a))
* **deps:** update quay.io/hummingbird/go:1.27.1-builder docker digest to ed97ed1 ([1ce5caf](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1ce5cafae0a58fd66109e51d3c969cb30600c32f))
* **deps:** update quay.io/hummingbird/go:1.27.2-builder docker digest to a29ec93 ([6c81318](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6c81318ad5307326946f56212953a3a398879149))
* retrigger CI ([ef32137](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ef3213799153577913439d820b87be6d79e4b241))
* retrigger CI ([7b61b98](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7b61b988521334680d2c6151ffcbc6f006f5f70b))

## [3.2.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v3.1.0...v3.2.0) (2026-09-16)

### :sparkles: Features

* **auth:** configure and validate the resource-server auth mode ([a8fa10d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a8fa10dfafe7424f62af65ebeb47ad07a2f8bb2e)), closes [#582](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/582)
* **auth:** serve MCP requests in resource-server mode ([e11a230](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e11a2308b35a5756d0d73f06995e3644395f5cd5)), closes [#582](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/582)
* **issue:** cross-repo dependency support via optional depends_on_owner/depends_on_repo ([905f6f4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/905f6f45865ee1af9e582ffb00ef71f8ef162b5c))
* **jwtissuer:** sign Forgejo Authorized Integration tokens ([5d9768f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5d9768f05aeeb56baa1d44ec2f147f29d5b9ec78)), closes [PKCS#8](https://git.b4mad.industries/agentic-forges/PKCS/issues/8) [#582](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/582)
* **oauthrs:** validate provider-issued JWT access tokens ([ce7d5ca](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ce7d5ca7c254d24ce4efb0d15c84d48ac5d29a93)), closes [#582](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/582)
* **packages:** add list, get, delete, and file listing tools ([9281d5f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9281d5fc410551007d9d35da90dcb2d8d5ab6b2c))
* **repo:** add get_commit_statuses tool ([ede6d79](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ede6d793ae0a5275b3ba76e25c014e4d9c98c057))

### :bug: Fixes

* **auth:** refuse a -resource whose path is not /mcp ([3346d99](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3346d996249b5476215b264c978ae6510f8a09cd))
* **issue:** 🐛 refuse a malformed cross-repo owner or repo argument ([3366391](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3366391d1ea01510240299834f40523c4e47bac3)), closes [#535](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/535) [#535](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/535)
* **issue:** address PR 535 review — remove-side cross-repo test, README docs, harden self-dependency check ([a7342bc](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a7342bc0bf6f12fec4e4519ae52c396b6a200675))
* **issue:** compare owner and repo case-insensitively in the self-dependency check ([3348d12](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3348d12980c0dcd166d39201c1eabfe6eec16255))
* **oauthrs:** finish a key-set refetch when its caller goes away ([e00ff47](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e00ff4769b44e827dfe663da094cfe5ab8262379))
* **packages:** emit files total_count and list has_next ([9945c3d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9945c3d78b3d67da29d70eca719eb4b62aaba742))
* **repo:** import v3 module path after rebase onto main ([cf6de11](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/cf6de11cfc8f5972c831d19ad3e6f72c250a912e))
* **repo:** share status mapping and emit total_count ([66a009a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/66a009a853b741e464dd33ddd64df6fc49125229))

### :memo: Documentation

* 📝 correct the stale bd dolt push note ([3d13b3f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3d13b3f916093fab4dea6d15bf65e4412530d206))
* 📝 credit nesvet and decarvalhoaa, refresh two stale entries ([50e3078](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/50e3078dc19015a50b1b1dfaecd102779af4fe73)), closes [#527](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/527) [#528](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/528) [#533](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/533) [#542](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/542) [#543](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/543) [#591](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/591) [#593](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/593) [#146](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/146) [#545](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/545) [#573](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/573) [#585](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/585) [#586](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/586) [#589](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/589) [#584](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/584) [#118](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/118) [#483](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/483) [#487](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/487) [#507](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/507) [#534](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/534) [#536](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/536)
* 📝 document 22 missing tools, 4 resources, and drop a fixed blocker ([34ab424](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/34ab42458a05c8e84742d3baa1caf77acb10b589)), closes [116/#117](https://git.b4mad.industries/116/forgejo-mcp/issues/117)
* 📝 replace the stale [#124](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/124) retrofit umbrella pointer ([7b1976b](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7b1976b0cd5b662cb28cf4815c04ec00801b2059)), closes [#596](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/596) [#593](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/593) [#596](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/596)
* **auth:** say why the audience 403 carries no challenge ([976c458](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/976c458cfcdba7f36724c49804706ccf2495f4f3))
* correct the resource-server guides against the live deployment ([00c716e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/00c716e24bbfb2131d11bc34360c801fb434a565))
* **openspec:** 📝 close two drifts in issue-dependency-management ([36f7a67](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/36f7a67872c1cf548ecfc24cdbbe651161b43c95)), closes [#598](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/598) [#535](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/535) [#598](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/598)
* **openspec:** add issue-dependency-management capability package ([e0f6048](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e0f60482d96206b6a7731996f65ffda0353afe74)), closes [#487](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/487)
* **openspec:** add tasks for oauth-resource-server-mode ([d60ce5e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d60ce5e8f5ae064be1b2d08a129d3011ab7b4b42)), closes [#582](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/582)
* **openspec:** align oauth-resource-server-mode with what landed ([99dd3d5](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/99dd3d5615afeafdc4009170cdb189131385f3a3))
* **openspec:** anchored Showboat demos for the resource-server capabilities ([255f6ea](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/255f6eabaed0502e94451526e00f85fc84578084))
* **openspec:** archive oauth-resource-server-mode ([70f2fc4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/70f2fc40c885f0631cede7296b92cc3c8c0f8873))
* **openspec:** design oauth-resource-server-mode ([529dd4e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/529dd4e55d0c329ce68b484c898b44d15721c4bb)), closes [#582](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/582)
* **openspec:** fold spike results into oauth-resource-server-mode ([b033314](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b0333142e99a8059fbafb5f5b43dc5eb263773ec)), closes [#582](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/582)
* **openspec:** propose oauth-resource-server-mode ([5db2fe0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5db2fe0a98113ae20d00b3f356406f738f50de0a)), closes [#582](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/582)
* **openspec:** prove the stateless-http-auth delta in the demo ([50fee17](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/50fee173ccae8a2cd9f1bb87665d7d3c5474987d))
* **openspec:** record the live negative checks for resource-server mode ([5b065d6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5b065d6b7288bb5993da85f06e8a63364e552de2))
* **openspec:** record the review follow-ups on resource-server mode ([0364aad](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0364aad82d9bceda89aafc93064e14c14ac0f297))
* **openspec:** refuse ambiguous Forgejo issuer URL spellings ([e0d0cdb](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e0d0cdbd54cfa65794653ed08418a35ecc82751a)), closes [#582](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/582)
* **openspec:** specify oauth-resource-server and forgejo-jwt-issuer ([c8228f2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c8228f22a330ba79f42a4eea672658f3956bce7c)), closes [#582](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/582)
* **openspec:** write the stateless-http-auth delta for resource-server mode ([80a340f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/80a340fefbbca372c0197c54746e9493ce1efd8a)), closes [#585](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/585) [#588](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/588)
* operator and user guides for resource-server mode ([86305a4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/86305a463667791d254eace8ea79c0d30003cbde))

### :barber: Code-style

* **forgejo:** lower-case the version parse error ([03da0a0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/03da0a0c9e7c3acdbe39f3761e6e9a283e5cfcb6))

### :white_check_mark: Tests

* **auth:** run the transport conformance table in resource-server mode ([64bf744](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/64bf744bcfa6d8f182178c2e20d4ef5169b8e061))
* **jwtissuer:** show minted claims and pin the signing key under a staged key ([0cd6f53](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0cd6f533f5d9dccfc12d97c8a5f9312af0d1aed8))

### :repeat: CI

* 🚀 fail the build on a tool or resource missing its README row ([750213f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/750213f42178fb6933ef6de09b7d84cf310b2b18)), closes [116/#117](https://git.b4mad.industries/116/forgejo-mcp/issues/117)

### :repeat: Chore

* 🔧 archive the commit-statuses change ([22f8df6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/22f8df6a8ed8704f4f81df9045174ceefd4ba95c))
* archive the packages change ([56163a3](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/56163a30088f468cb72ac388dea593f25fa9e634))
* **claude:** renamed the command, it was shadowing anthropics code-review ([0fa52ec](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0fa52ec5d0c49d9c06f0d58c1681ce2d96afa905))
* **skills:** update project-wide skills ([619aacf](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/619aacf41bd78df4dda6a97ce09e139ba36b5730))

## [3.1.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v3.0.1...v3.1.0) (2026-09-14)

### :sparkles: Features

* **issue:** accept label names on create, assignment and replace ([e721fff](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e721fff0a767cbe85d7341e31d2ed7117c38bafb))

### :bug: Fixes

* **attachment:** address PR 534 review — release attachments DID accept base64, dedupe source validation, self-building sweep test ([4317cc9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4317cc9f8b147b501ba27a275645314fc0b48626))
* **attachment:** harden create_*_attachment against runaway/stuck uploads ([0825918](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0825918a33e4d54237211dc30f2a236c412db35b))
* **ci:** 🐛 point CI tasks at the current release-tools image ([a0a9989](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a0a9989ccf6c0fe87c6ef00c91d99d04f9ac40f6)), closes [#574](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/574) [#574](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/574) [#574](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/574) [#574](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/574)
* **transport:** let an operator bind a single loopback family ([5dad093](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5dad093764f76b69860977636c92d8befd10acd1))
* **transport:** refuse to start when a loopback port is taken on either family ([5719ea4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5719ea4df5103630ecb231eeaf18ef98684f1560))

### :memo: Documentation

* describe label names on the issue tools ([464a7b7](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/464a7b7763d55aa5d363d2e479ad32c9dcc2ee76))
* **openspec:** 📝 archive network-transport-hardening ([5864074](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/586407420550eac945716494a50b89d855011f09)), closes [pre-#545](https://git.b4mad.industries/agentic-forges/pre-/issues/545) [#586](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/586) [#586](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/586) [#585](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/585)
* **openspec:** 📝 archive upload-safety-limits ([1f959b6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1f959b62aae27273cf8d047bd878fb02b51f6108)), closes [#534](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/534)
* **openspec:** 📝 correct the --host default in the proposal ([7064827](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/706482721c973a6f7883b5f87b68d8abc45314c1)), closes [#586](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/586) [#586](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/586) [#586](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/586)
* **openspec:** 📝 write the 13 placeholder Purpose sections ([0e3044c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0e3044cc3fc141be7e42c1c267a7a8ecd89c4217)), closes [#574](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/574) [#574](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/574)
* **openspec:** add Upload safety limits requirement for attachment uploads ([699c105](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/699c105fa61262ad196ddfda3219ed75436c0984)), closes [#487](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/487)
* **openspec:** make network-transport-hardening archivable without contradicting stateless-http-auth ([efcd8fa](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/efcd8fa9484f835938e417b6a869f05496c645e2)), closes [#562](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/562)
* **openspec:** propose issue label assignment by name ([cd41dbd](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/cd41dbdd394673d3b1a4cdf95b8aeff443264da9))
* **openspec:** put stateless-http-auth requirement statements on one line ([e0a8813](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e0a881322e91708c9b4b23a017f45bd940dcbde6))
* **openspec:** write the Purpose for network-transport-binding ([395ac31](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/395ac3151248afacd48448a8c31052c9f61417c0))

### :white_check_mark: Tests

* **attachment:** prove the upload timeout actually fires ([afc81c6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/afc81c6ff6204ddb762b21525b51b01715d10a56))

### :repeat: CI

* 🚀 bump the pinned release-tools image to v1.0.4 ([52f290c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/52f290c1c87e7391061a39a60826b33791dfae75)), closes [#574](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/574)

### :repeat: Chore

* archive the issue-labels-by-name change ([729cb91](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/729cb91f575bd9aab8f8525f15312a4e0a84c3e3))
* **deps:** 🔧 update golang.org/x/crypto to v0.55.0 ([b9bf62a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b9bf62a76b9bf8b43acf71ff35828fa2af3a1fb0)), closes [#579](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/579) [#577](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/577) [#577](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/577)

## [3.0.1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v3.0.0...v3.0.1) (2026-09-10)

### :repeat: Chore

* **deps:** update module go.mongodb.org/mongo-driver to v1.17.7 [security] ([85d6655](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/85d66556a33f4f37bbef6b849880b8be0ea97157))
* **deps:** update module golang.org/x/net to v0.56.0 [security] ([2c80f97](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2c80f9704e21ba39f3d6eee7bb3a67ab3eba8804))
* **dev-env:** resolve the forgejo-mcp executable from FORGEJO_MCP_EXEC ([9bfeb99](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9bfeb9904721d889bfc7c323d58720853eebe9e7))

## [3.0.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v2.35.0...v3.0.0) (2026-09-08)

### ⚠ BREAKING CHANGES

* **security:** the sse and http transports now bind 127.0.0.1 by default
and reject any request without its own Authorization header. A deployment
serving remote clients must set --host (usually 0.0.0.0) and declare
--allowed-hosts; a single-operator deployment that relied on the operator
token being used for anonymous requests must set
--allow-operator-token-fallback. stdio is unaffected in every respect.

Closes #545.

Co-authored-by: synath <synath@users.noreply.git.b4mad.industries>
Assisted-by: Claude Opus 5 via Claude Code

### :bug: Fixes

* **deps:** 🔧 tidy go.sum after the mcp-go v1 bump ([db0c589](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/db0c589d7608e52c026707ee1eb171011018bf16)), closes [#554](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/554)
* **deps:** update module github.com/mark3labs/mcp-go to v1 ([45b4091](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/45b409156102c3059bdf5189a02d7047837a8c04))
* **log:** cut a truncated header on a rune boundary ([b8d38a9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b8d38a9d776e7729bd1a225ca02da39c537aa8d7))
* **security:** bind sse/http to loopback and require a per-request token ([305bc62](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/305bc62f14bd05603c065fcecb2f84044bac4bcd))
* **security:** bound the RATE of refusal logging, not just the size ([5445ab9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5445ab9a8796404015fbcd54192e6ec01573e6d4))
* **security:** drop WriteTimeout, which capped the life of every stream ([616671f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/616671f8a19f7b228aad14a62ef9030ac35cbd75))
* **security:** land [#545](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/545) network transport hardening on the /v3 module path ([ea29e82](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ea29e8297dbb40dc628d1fae308576e5dd4050fd)), closes [#562](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/562) [#562](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/562)

### :memo: Documentation

* **security:** correct a comment that described the rejected design ([0a4abd2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0a4abd2ddcaefedf588151f588be09a05b6875f6))

### :zap: Refactor

* 🏗️ bump the module path to /v3 ([bc31ad0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/bc31ad0e24bee342866811445472eb253ca36d4f)), closes [#545](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/545) [#545](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/545) [#545](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/545)

### :repeat: Chore

* 🔧 make Renovate raise vulnerability PRs via OSV ([238234a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/238234a74abdbcf5d603857f42af6382e54f36ba))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 114d1b0 ([42996ff](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/42996fff0d12a148a7b4de7de2ef54db285745de))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to fc73766 ([eaf7954](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/eaf79542a3771fbfe8f151ba9ac2c25ec9fda5bd))
* merge main (mcp-go v1, [#554](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/554)) into the [#545](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/545) integration branch ([43219b4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/43219b49c7d7a87861f6451b3102312427cf5213))

## [2.35.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v2.34.1...v2.35.0) (2026-09-06)

### :sparkles: Features

* **actions:** add cancel/delete run and run artifacts ([3734aa2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3734aa290b9fff271daecf7ee58897e5591812e3))
* **repo:** add get_repo and edit_repo tools ([baa594c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/baa594c00eda1e9881fd5c1cd43b50e4e945bb96))
* **repo:** add repository topic tools ([0db8b67](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0db8b67961f48c4d52a6c9e6e4674a55e8385334))

### :bug: Fixes

* **actions:** use `t.Error` in httptest handlers ([9fd616d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9fd616d84f1621d5efdf593300463182d7db6456))
* **deps:** update dependency @fission-ai/openspec to v1.10.0 ([842f0c8](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/842f0c88df5aee193be391ce39eea46e52314c6e))

### :memo: Documentation

* 📝 add a security policy and point reporters at it ([008621f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/008621fcd7190644d124396ad98b027c0f24a52b)), closes [#545](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/545)
* 📝 tell agents to prefer resource reads over tool calls ([5e6d035](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5e6d035a90788a40a910a2542ee170fbf992404d))

### :white_check_mark: Tests

* **upload:** cover sibling-prefix upload-root rejection ([a412fa7](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a412fa7d1652aa0906b67b25d641b68c7733e7bf))

### :repeat: Chore

* 🔧 archive the edit-repo change ([be54fb4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/be54fb4e3c2ef5454e7e7ec41b48247654036290))
* 🔧 archive the repo-topics change ([d2e0d00](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d2e0d0053000f83c83afe2f873ef387709417f7d))
* 🔧 archive the workflow-run-control change ([3d64bec](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3d64bec313b3f3488dd9f96f0a500ff8342490f4))
* **agents:** update them all ([66af5ab](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/66af5ab8c6616d4c2cd520f84e985f4131f8eda1))
* **beads:** reconfigured to use hub.dolt.b4mad.industries ([78828b7](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/78828b74b140a4cfe982969adb5355a5df091c96))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 116df88 ([d8c8d07](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d8c8d07e67a4d55d894ebfc3569ebf663a1529bf))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 1212c3d ([30b7567](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/30b756706b947a032e27b1953194bc5fecad8918))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 57621f2 ([b9c8262](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b9c82625988f63a4c42f939a13447bf9ede356c6))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 7ea0a84 ([d192dc5](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d192dc5563b4d7d528972d9e149622be225baba2))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 89c1c9b ([b308ca1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b308ca134d2e09ff1c9583e2be0b7c555b47b7b0))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 8f4f90a ([04af06a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/04af06a505f5d94b793eb3967c85407e8ec52147))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to b9e0bf1 ([df678ea](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/df678eab55b849285124d4a0c2516f7714b1a570))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to bc8e563 ([7222eb8](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7222eb8ad5dc38ad1eb5ee4a9dd7b6271ea7bd64))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to c22dae6 ([2e62193](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2e6219385ab70cc34e568f1790ce66d6017c95db))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to c435c1e ([b159330](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b1593302edacb3dcbed5ef5861d3a2125e33d628))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to faa60cb ([c56dd8c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c56dd8cadfdc992be46bf937ad80d8fec7afe644))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to 0f227da ([16b03de](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/16b03de45727d55e70ab8ef941d21059acc532e6))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to 1610c33 ([1c028df](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1c028df1fd402f38e388f5f1691a8303d46b5e97))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to 25635fd ([b99e451](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b99e45191632da2ed568788f2f250429ab6b2ef9))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to 2d3bc72 ([d626b9f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d626b9f35894d26cf562741d1537c6d4ab9137ab))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to 34445e9 ([f0ce467](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f0ce467c936c1bf68a44b64f6e4cec4d3515f962))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to 8be947f ([3d5e9f8](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3d5e9f8d8cf88200c63320ccb7c6dfbc05a8da69))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to 8e77444 ([b2d23ba](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b2d23ba155ef8e5c6130813124397479e2581142))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to b206830 ([444bd52](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/444bd525725e0c755fb36535648301bd0985e147))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to b3ffe05 ([5ee8312](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5ee8312375e56a923491fc972b095ad2dd935373))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to d203a1f ([2eede41](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2eede41a13c16bb83bd93099fdfd214cbd9beb42))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to d2d9202 ([f6d723d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f6d723d85d15370c0d26192d2923ce1be0e189a6))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to db9c895 ([9894616](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/98946163c83cd06ca00368b29c0c5692cb1478b9))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to e288dfb ([cfbbc60](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/cfbbc6074812d5694b56d4a1148de2f792fbe1ab))
* **skills:** add openspec skills, updated the rest ([5fc8e7a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5fc8e7af91f613e2a8ba5ccbb787e555cf7b4e9d))
* **skills:** updated ([d817022](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d81702251469250be5240f7657e5de2993a34ff3))

## [2.34.1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v2.34.0...v2.34.1) (2026-08-21)

### :repeat: Chore

* 🔧 add castra:release onboarding preflight check ([e50d68b](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e50d68b7cfdcb6d07b191175767bbcb71d11135d))
* 🔧 add release-manager list to OWNERS ([c2a592d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c2a592d8aefdbb899f0423e9f7121300a8698b15)), closes [#523](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/523)
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 7199380 ([72cad89](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/72cad891e3812477c14aed7aeec35234db521fbe))
* **deps:** update quay.io/hummingbird/go docker tag to v1.26.7 ([d05f651](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d05f651d281a08127d7f7ca936f555b1a2b02aa0))
* **deps:** update quay.io/hummingbird/go docker tag to v1.27.0 ([12c46f1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/12c46f11fd41f7ac82c394f3170f74e2452fd751))
* **deps:** update quay.io/hummingbird/go:1.26.6-builder docker digest to 9985f49 ([b9b2ff6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b9b2ff64d7d523f70bbd8656b9f5ac2f196e9d15))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to 053da9c ([99d63ee](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/99d63ee0d144de7ec6e6fad21e7718fa04460482))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to 8602056 ([6e60d3d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6e60d3d7512657b6a9ae2ea5de2a24ebf82022f7))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to 8b25151 ([4734040](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/473404035e81e38a85547a50d473ce9da1224605))
* **deps:** update quay.io/hummingbird/go:1.27.0-builder docker digest to ad74bc6 ([c35811e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c35811e7726c188f71acd77710e989362a05e3d2))

## [2.34.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v2.33.0...v2.34.0) (2026-08-19)

### :sparkles: Features

* ✨ carry Forgejo's X-Total-Count as total_count on paginated envelopes ([a0e0f07](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a0e0f07dbc701b9431ea603dff7254f6969b5134)), closes [coordination#307](https://git.b4mad.industries/agentic-forges/coordination/issues/307)
* ✨ print a Claude prompt after creating the PR review molecule ([90b8427](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/90b8427b100ec5d631f56978331c7a1814f5b07d))
* 🔒️ make file_path attachment uploads opt-in ([8b35313](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8b35313ea0007bb3c5cafbef06efea693c45d299))
* **attachments:** accept local file paths ([e25565c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e25565c2a1e10ae0af4f5af9a86e284ca88df631))
* **issue:** expose due_date on the issue resource template (daikon[#93](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/93)) ([78fab02](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/78fab02772eab35798cc6d0f2009c5cd666716d0))
* **issue:** expose due_date read/write/sort (daikon[#93](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/93)) ([bc48f91](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/bc48f9129cba76d5879de17c75901f4b39cdab99))
* **resources:** bounded issue-list and comment-thread resources ([5a8d606](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5a8d606d1dfa0eb72e9435e912fab12e7d07c064))

### :bug: Fixes

* 🐛 correct the branch_protection rule encoding guidance ([d0ca05c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d0ca05c8d1a968ccb6b61ece3130a59baf7b13be)), closes [#503](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/503)
* 🐛 drop total_count where Forgejo never sends X-Total-Count ([c5700f9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c5700f9de6836df6a6bb5e759a90f94703a223ea))
* 🐛 label resources dropped a row per page and ignored the query ([1ba62fa](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1ba62fabdef8001d42b413b1dc23bed2676a80de))
* 🐛 offset comment threads that fit within one page ([354ef07](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/354ef07b613d889f90bf35c68e0f24d64dbecc5a))
* 🐛 read wiki revision totals from the body, bound the page total ([36a8653](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/36a8653abc2e77d65498d75a08d5dff8f96cd9ef))
* 🐛 stop the CI guard reading a stale PaC status as a failure ([31bdbbd](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/31bdbbdfa9bae502342aa4d8a18315981311d63f))
* 🔒️ escape the release attachment API path ([beabef9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/beabef9e7d3ff7ff05fc9efaffb6680c0ba2587a))
* 🔒️ stop passing the PR title through PaC substitution ([36c5e39](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/36c5e39516d53e4ec9bedcff10d3fef8c55b9dfc))
* **deps:** update dependency @fission-ai/openspec to v1.9.0 ([f4b3239](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f4b323994b4d6ded3c8d61379ca5c14ea6c6bd8f))
* **issue:** stop the sorted issue listing swallowing a missing repo ([6681329](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6681329741d27d1a77ceee0d53d72a5fdae1208f)), closes [#483](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/483)
* **openspec:** keep requirement statement intact ([73d4d9a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/73d4d9a69ee042a526f720d9b4ea15057e03d4c5))
* **resources:** register the bounded list templates with their query expansions ([d879ca1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d879ca13233871ccc7e143b89fcec490e23bb1ff))
* **resources:** stop the bounded lists skipping a row per page boundary ([be9e4b4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/be9e4b4a330c16e61cd4f5883c120738ab17a044))

### :memo: Documentation

* 📝 correct the design decision that prescribed the over-fetch ([53262f2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/53262f2e1ffbb5d48eaac1eaaefccdfdf7eec7f1))
* 📝 credit pisco for the file_path attachment uploads ([db57c36](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/db57c360733b3a8fa618241fbf96377804d35647))
* 📝 distinguish envelope total_count from resource-local counts ([65a12d4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/65a12d4e48a4350a213a06fc7289c0e6d11c093c))
* 📝 document the tag pipeline that runs after `just release` ([abac3e9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/abac3e95a6020e3b31665c687c011ecbb10c2068))
* 📝 openspec proposal for the total_count envelope field ([f2abc85](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f2abc856de76bc85ee119c048057b03d3458a537)), closes [coordination#307](https://git.b4mad.industries/agentic-forges/coordination/issues/307)
* 📝 propagate the client-controlled bound to the collection rule ([1dc6aba](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1dc6aba87b8e066326f8052b66fc4ccdb8d391fa))
* 📝 re-capture the file_path demo against the upload gate ([87b3781](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/87b37813fbdfe2706bbbedfb16bca076ac6ada80))
* 📝 state the %2F requirement for slash-shaped label filters ([e4400f4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e4400f4f73971f7c7119ad76dfb6f0925f0b5e83))
* 📝 state the paging invariant by contract, not by header ([74df574](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/74df574e10c78917a57026da94c692bf42838964))
* 📝 warn that an unknown label filter returns everything ([0111e7e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0111e7e256b573f1a5a181660dd844fea713e590))
* **demos:** add file path upload proof ([01af0db](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/01af0dbdc69ee82972314e5e1c7c1144971e4c8d))
* **demos:** bounded issue-list and comment-thread resources walkthrough (showboat) ([4ef4be2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4ef4be270ff6710c2e61f8603653c9179ca5226e)), closes [forgejo/forgejo#1024](https://git.b4mad.industries/forgejo/forgejo/issues/1024)
* **demos:** complete the bounded-lists walkthrough against the fixed template registration ([b70cfe3](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b70cfe31fa3e11beca80ff059b4ec5b25c770b23))
* **demos:** issue due-date walkthrough (showboat) ([596566c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/596566cd71688412869eed39baaf79e70f4a551b))

### :white_check_mark: Tests

* ✅ assert a zero X-Total-Count marshals as total_count 0 ([7d0e1db](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7d0e1db036aa34290407ca36a76baa93d585c42c))

### :repeat: CI

* 🚀 assert CI actually ran on a PR, not merely that it is not red ([49b3a7c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/49b3a7c264586bafa53eddc29343aa684f415c24)), closes [#483](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/483)

### :repeat: Chore

* 🔧 allow synath to trigger CI ([ece8042](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ece80423e54bf1b132464bfb101b4ca02af3cdb5))
* 🔧 archive the attachment-file-path-upload change ([9314c90](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9314c909bfcc81ebb4366411bbe1857d107401fe))
* 🔧 declare the castra:release label ([8fb985a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8fb985a845306215d800a9cfc2c85b68f9d0c92b))
* 🔧 union-merge the beads interaction log ([6c6e8aa](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6c6e8aa2f52f7df80c0b51f5168abb8bdc75e788))
* 🔧 update enable-semantic-release to v1.4.1 ([f9dedf1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f9dedf16e8aeadb46eb075ad08439b3a74afb9c4))
* 🔧 update enable-semantic-release to v1.4.2 ([e6a8595](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e6a85958fd963cdb54a081b93c89bf13503525f6))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 048d54f ([d219919](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d219919ab5809b8487165b8f0db76e9bbfb531e2))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 1b171b7 ([7fcd880](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7fcd8808e08c74d53f5f7f89645064f38b2f9d3e))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 6c338de ([61f5127](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/61f51277b329d31d022bbe66a84799284a4841b2))
* **deps:** update quay.io/hummingbird/go docker tag to v1.26.6 ([13cb059](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/13cb059bb2d5b6e46857b1ce238773edcc523c78))
* **deps:** update quay.io/hummingbird/go:1.26.6-builder docker digest to 4a8c3a1 ([13e7c8f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/13e7c8f0e363b15c92d20fe6570fe50aedccbe7b))
* **deps:** update quay.io/hummingbird/go:1.26.6-builder docker digest to 4c7a4f1 ([f65e087](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f65e087c19aebec2fdd3c7acdca4d8553a1e60f8))
* **deps:** update quay.io/hummingbird/go:1.26.6-builder docker digest to b157afc ([1767320](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1767320be89d0e06e0254a22a29d6425c9c3e971))
* update the interaction of the beads ([cb10c84](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/cb10c84f586f7bff56e38c1f7bfcf8fe3300247e))
* update the interaction of the beads ([0b91026](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0b910265bf1f278dea2991e8d7744aa5e2e139ba))

## [2.33.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v2.32.1...v2.33.0) (2026-08-14)

### :sparkles: Features

* ✨ add assign-and-request-review step to PR review molecule ([a946664](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a946664f876274299d645babfe5e567ff8cbfb34))

### :bug: Fixes

* 🐛 point the release preflight at the canonical remote ([4d9bbf4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4d9bbf435eb2fa8d48d5213f3bf067eee9ff79cb))
* 🐛 reverse inverted dependency edges in PR review molecule ([dd0ee2d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/dd0ee2d9e1b4b44a1978e8f1b27aba103046d9a1)), closes [#487](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/487)
* 🐛 stop the client singleton from killing the test binary ([6f9ed7d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6f9ed7d935062b2ab66b1739b02353bd5c7909f7))
* 🔒️ escape user-supplied segments in raw-HTTP API paths ([39c083d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/39c083d4dd42547efda7f065b2a6586e310919f1))
* **deps:** update dependency @fission-ai/openspec to v1.8.0 ([107bd44](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/107bd44882107b515d454dce7052e966d80ebc4d))
* **deps:** update module github.com/mark3labs/mcp-go to v0.58.0 ([99b3da3](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/99b3da385e0ffa4e987ce85569cb80b4cd81cc54))

### :memo: Documentation

* 📝 correct the dolt push and stash session-completion steps ([666a38f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/666a38f241fc82027a14f5f995d3614784c3c60c))

### :repeat: Chore

* 🔧 add repeatable PR review molecule ([d69c51c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d69c51c86c443558331c4605014d121576b59fdd)), closes [#481](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/481)
* 🔧 catch hard-wrapped openspec requirements before CI ([1b59bcb](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1b59bcbe492d92ac16d3f888c7df9942f5fcfa1a))
* 🔧 close PR [#483](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/483) review molecule beads ([ee75486](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ee75486b20b521877ea555c07579e6adbca04d61))
* 🔧 close PR [#487](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/487) review molecule beads ([fd4590d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/fd4590d7d4e02a16fe204a830cf60cde3904f696))
* 🔧 declare the label vocabulary in .castra/labels.json ([19a0059](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/19a0059e6386f9613b10efbc195a27818dab81a0)), closes [#487](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/487)
* 🔧 record PR [#483](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/483) review session in beads log ([ee5fa7c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ee5fa7ce8f6907ee15f0b289df4d1ba570f853a8))
* 🔧 record PR [#487](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/487) review session in beads log ([14be491](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/14be491fe8ce2957c8fb2d94ddc0125030b2fb81))
* 🔧 record the API path escaping fix in the beads log ([8f3009a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8f3009a9d9d5ca86362624311c21d1452d9d6b43))
* 🔧 record the flaky-singleton fix in the beads log ([d259f7c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d259f7cb3714f2c010976dfe1fdd6ac235442e28))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 101a09d ([694014b](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/694014bc7f73e0f29bd7548544227634876ff6fa))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 4ba8960 ([7180757](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7180757ac10020c822d7e73d83316931e0521f5c))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to a4e512a ([2d79edf](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2d79edf751afd2f7e555eed6d3ab1d4e4f96f52e))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to ba6d97c ([84ca7f4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/84ca7f42cc9f97a4749f14caa1c3fbeca7364d6a))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to d885d5c ([6a7e35c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6a7e35c704cd95c9d94fa1568b4b0eebca6e51f8))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to eedfa67 ([1180194](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1180194af5d888e00f2557f39d78def732480e2e))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to ef510aa ([69745e3](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/69745e3e0a8d6a6107730a27390d8fd869bbe420))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 0ce86d3 ([3eca879](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3eca879e4db848a50ad97a9423b8838f9d39372f))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 1864beb ([5eaf586](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5eaf586d5cdfced50690beac9a7e7599e6dbae00))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 5f331df ([ce563bd](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ce563bdc3f2a5340cfaff976819c397ec2e4ac0c))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to aef1550 ([ddb600e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ddb600e0fc3d3865c24921fd8778ae12c05c3ab0))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to c7c22dd ([0758352](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/075835258e6a205f9bdd6798f6b3ee2503269bf7))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to cc410e4 ([320b329](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/320b329680e1fc4a1664c4a6fdf7985e6a9c1070))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to f0ec1a4 ([0f951b8](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0f951b84d322c72115b8600864db77b8aad0b59a))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to f61609d ([6bdc4ee](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6bdc4ee4689b176f02e5a76935b0c737734e1853))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to ffd9384 ([c8f64ea](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c8f64eaf0df03e0a2ed0f98d913415bfdf595b47))
* **deps:** update registry.access.redhat.com/hi/go:1.26.5-builder docker digest to 1864beb ([2ccd0c6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2ccd0c61cf04264de58a4ea0aef3d70932a1af00))
* **deps:** update registry.access.redhat.com/hi/go:1.26.5-builder docker digest to 5f331df ([f533799](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f533799019ae85fc5f9b8526ab72bc991b729345))
* **deps:** update registry.access.redhat.com/hi/go:1.26.5-builder docker digest to aef1550 ([d62a813](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d62a813892c96ba58b4c944140528780a71462c1))

## [2.32.1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v2.32.0...v2.32.1) (2026-08-06)

### :bug: Fixes

* 🐛 move Repository CR out of .tekton/ so PaC can resolve PipelineRuns ([ac51b0f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ac51b0fc12eb2a3146600408d66ff784759c8e3f))
* 🐛 rename Go module path to git.b4mad.industries ([2f20def](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2f20def2527c896f3e20d3f18f707f2fbd725b43))

### :barber: Code-style

* 🎨 gofmt import order after module path rename ([6578126](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/657812609b407fa447d19b3b70619241aa1ef50e))

### :repeat: Chore

* 🔧 add gofmt pre-commit hook ([dc7b733](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/dc7b7334a46140ad908f222fe7a993d6282af61a))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to a68f467 ([6648a90](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6648a90e03cf864c0b04c56278d14408ccfc58a4))

## [2.32.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v2.31.0...v2.32.0) (2026-08-06)

### :sparkles: Features

* ✨ add search_issues for org-wide issue search ([2470d6f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2470d6ff38cea69add1d180f15d1c05e73b0eaf0))
* 🔧 let Renovate track the Go module dependencies ([dbe018f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/dbe018f5f5c6231a4f3b5c2f108c94651740662a))

### :bug: Fixes

* 🐛 enforce the instance pagination ceiling in search_issues ([32f0dda](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/32f0dda45acf12c033a7da5d447f84e43c794a40)), closes [#458](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/458)
* 🔧 fold the dead release-tools Renovate config into the root ([11863e1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/11863e1c97c02be2cde263833ccc1291629ab25b))
* **deps:** update module github.com/mark3labs/mcp-go to v0.57.0 ([37e4923](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/37e4923706e6b6cd4a4a631cd574fbc3435c059b))
* **deps:** update module go.uber.org/zap to v1.28.0 ([c8e8ebf](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c8e8ebf9409aac8f1c38d2e760598e4a4e67dc0e))

### :memo: Documentation

* 📝 add openspec change add-search-issues-tool ([4f5e458](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4f5e458d76476747ababe0fffb7af17fe6a73e17)), closes [#452](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/452)

### :repeat: CI

* 🚨 drop PaC annotations that on-cel-expression overrides ([c78b332](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c78b33208a0b761689726a1b6a146af780475535))

### :repeat: Chore

* 🔧 archive add-search-issues-tool and sync its specs ([2822ccf](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2822ccfd2d7f7baa4521d5c34a2b839fb692f641)), closes [#458](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/458) [#452](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/452) [#458](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/458)
* 🔧 enable semantic-release driving for this repo ([c7cf825](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c7cf8257c22d9de626352e0f86bdf83de6b6e2cd))
* 🔧 pin release-tools base image to a versioned tag ([fabbc2d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/fabbc2de7b8627b2c3ed9e6bbaed97725e2f05b6))
* **deps:** update dependency sigstore/cosign to v3.1.2 ([884461e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/884461e2555ca354434850b0a6051bbd99cca952))
* **deps:** update dependency sigstore/cosign to v3.1.3 ([2f7150a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2f7150a7c85557b2f0e9f9be9bbaff1225c7a6f9))
* **deps:** update module github.com/google/go-licenses to v2 ([8fcd322](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8fcd322262d8eeeecc4db9cb2c1c4c0ccde82ae0))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 58b11e4 ([90339f8](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/90339f8e061cac08490aa131517ed1ffacf038bd))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to cbcd782 ([74700fd](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/74700fd77b1c960e3fbce22f48fc764e474361bf))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to b163b54 ([89cbecb](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/89cbecba38ebae55ac0d8e3362e2254200b948cb))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to bed8c1b ([b0cf075](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b0cf075c0e261942315f2fc8939530623ac62a57))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to fe0672d ([2bc56fd](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2bc56fd780e6706809a502d8c539c5f56da7b7b3))
* **deps:** update registry.access.redhat.com/hi/go docker tag to v1.26.5 ([cdac10e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/cdac10e9e3cecafe5c0e3abef4880284e7e24c69))
* **deps:** update registry.access.redhat.com/hi/go:1.26.5-builder docker digest to fe0672d ([6732c18](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6732c1826d24d976e396064b6466da9f90404656))

## [2.31.0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/compare/v2.30.2...v2.31.0) (2026-08-01)

### :sparkles: Features

* **actions:** add bounded workflow job logs ([34e1ca2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/34e1ca2da6ee30d46db8fe2b0e9df970c170dfec))
* add direct REST wiki support ([5b89508](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5b89508fdab43cae347363a3f37e9aeb7634988a))

### :bug: Fixes

* **actions:** address review round 1 findings ([b8ce4f5](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b8ce4f5af50d383ca167a2b1416b25e20079183f))
* **deps:** update dependency @fission-ai/openspec to v1.6.0 ([2986300](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2986300d689d40f1441c982f220fd10f5bb12a24))
* **deps:** update dependency @fission-ai/openspec to v1.7.0 ([04b1229](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/04b1229e8bed5632d6b4dcb61bf66de92cdb3894))
* **issue:** align dependency pagination docs with project standards ([0b58656](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0b586567375b085e027fd0a141c360f9f6720eb4))
* **issue:** correct dependency API contract and polish PRD ([3d5d3d0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3d5d3d06458886afc7091f7c6e678f51962b2a42))
* **wiki:** harden MCP contracts and pagination ([1d75d00](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1d75d00ebdc06176f44b830963e2ffd9bc191191))

### :memo: Documentation

* 📝 point project URLs at forgejo.b4mad.net/agentic-forges ([373bc11](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/373bc11e1c9848874ca3802085100912b0dd4646)), closes [#NN](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/NN)
* 📝 point readers at [#forgejo](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/forgejo)-mcp:b4mad.net for chat ([a3684b9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a3684b93fb2c15008458efd65783fd2b38d1a895))
* 📝 rename the release identity to b4mad-release-agent ([89071b9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/89071b95572d01deb808f8feae0217257697ca00))
* 📝 use the current repo path in the example prompt ([a71cedc](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a71cedcb64c5914802d9840889d819fec231f84a))
* **openspec:** record wiki issue handoff ([5aa1940](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5aa194020cade1c361c5b12aaa36daecdf12bc4e))

### :repeat: CI

* 🚀 repoint everything at git.b4mad.industries ([9cd5b7c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9cd5b7c078142ac14fb6fc46feefdff5328d36d6))
* 🚀 repoint the release pipeline at forgejo.b4mad.net ([95f4f9c](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/95f4f9c8842cc0abc0f9445bbda31d3bbd94fe61))
* 🚀 smoke-test the restored PaC webhook path ([8f07dae](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8f07dae99d81070582bc79643621e0529a99d644))
* 🚀 verify webhook signature validation ([34aab16](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/34aab16189fa936f49d30f67230b59e9c41aeebb))

### :repeat: Chore

* 🔧 add the b4mad MCP server and the castra triage persona ([327e9eb](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/327e9eb95cc32eb83361ea3fc6bdf72b7f163834))
* 🔧 stop Renovate rebasing green PRs into CI churn ([32d99a8](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/32d99a8eb82785fecf858afaecd71d63c7347a23)), closes [#359](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/359) [#324](https://git.b4mad.industries/agentic-forges/forgejo-mcp/issues/324)
* 🔧 vendor the caveman skills, mark .agents generated ([58f003d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/58f003d9168b01a335d4cbabc2f6eaff94447981))
* **deps:** update quay.io/hummingbird/core-runtime docker tag to v2.43 ([b94b4dc](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b94b4dcad401e5885746ed82749f5eb7ca20ba4e))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 04d24b9 ([2011c23](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2011c23320061df47f10c7c58e6a763d3ce4e567))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 32b7159 ([dece263](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/dece263349718b45f962c04f166f6b5129a41281))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 578a83d ([547a677](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/547a677d23bbc5ef33942e9413fa3176f842fbba))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 6ed1fc6 ([b8c4144](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b8c4144852cfe27a1bfa95ab3e4a92d86906a511))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 80bd4bd ([1cefce2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/1cefce278f463c9826dcd77cf651884b59bdd486))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 812c3ee ([ab9eaea](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ab9eaeae7fbaac3ec9d92496385895e481aee7bc))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 8792ecb ([21e924a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/21e924af55e92e0dbcfb517a330e87f15dd7507f))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 8e597a2 ([89fd1da](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/89fd1daaed60eeac16a7d080d8d37ed332c866a6))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 974dec5 ([ead8791](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/ead87918464cbd26f1ea99ced27d6d407665b64c))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 9d7373f ([5ffc5e9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5ffc5e97d9100873cc1926e2d2f410aae4af393f))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to 9eee418 ([704aab6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/704aab666e4cac2e439d59c2100080bf788a1dcb))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to a46b9b1 ([1822023](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/18220235b2643d36e41f8514f63e903741df3c53))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to a7366ae ([9b9489a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9b9489a7f8586dd4300aacaae0567bc4a9e28e4c))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to a9acec2 ([fd4cbfd](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/fd4cbfd686b23e81c2d25d5301225c872514a5a8))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to afde3d5 ([fb7e484](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/fb7e484eea5028b6fd73ecc74a01a7cda92a569f))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to b1cc97b ([11bdec2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/11bdec23ff94ecab8f31e1ea914ad48da1de2e8a))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to b437b9e ([a571c8a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a571c8af62ad2f7ac629d146a465987bc4aaf2ad))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to b714444 ([201910d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/201910d09d3493871d10082c6f6577717f475523))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to caa7dad ([0046a1e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0046a1e7379bee4ccfc9f51e3e26690a43de6855))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to dda9f3b ([8a56be7](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8a56be73c9e9a621917abc69d8a3988bd033a313))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to dfbb233 ([4239c53](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4239c537faade12a8377cfea0a0c0e4150a268d9))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to eb50a53 ([89031a7](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/89031a7085852766927b681accde6d0fe171f1a3))
* **deps:** update quay.io/hummingbird/core-runtime:2.43 docker digest to ff4c6de ([0672382](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0672382d0528bfdb56db437680556a4d621b8464))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 021bbd4 ([2be6bd6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/2be6bd663f757ecca669077f37f08fcc0b419237))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 0ab57a8 ([59ba14a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/59ba14ac10d5c71ca70af8a36b952c3c99cbb745))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 152f522 ([4939b71](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4939b71445a6ab901b8692e0a08d5045775a7db9))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 1c1f746 ([4b05f68](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4b05f68fd5ed8a095aae1d07ddfbadb9aa5bcf92))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 23a9a54 ([f805fa0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f805fa0483ffc26a00abc7d73da88b7191cd929d))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 26f5412 ([33e5648](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/33e5648fea5ee933e60ba1e02479390c73054a0e))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 2d3c2ea ([6fc6173](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6fc61734f23dd6928d0d05a238a3c76c41c6803a))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 386af8a ([f223721](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f223721190af180c8175cd8c66046f005f418184))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 38f1f53 ([4f9a8bb](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4f9a8bb366ac1272380f69c5c4514d265063d8d2))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 3a459a6 ([0ddbf75](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0ddbf754e2b270136069faeee2569c1436c39606))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 450f262 ([8704b6d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8704b6d9b9ca80b8b0a55d449860354f804ca682))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 4e697bd ([08e1a2d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/08e1a2d4f379621d4c6666dcb410332982adab77))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 5ce47e5 ([a914bd0](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a914bd0e8e199e5e25ca6b4d8d445ad41c742eca))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 634c081 ([bf3e4bd](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/bf3e4bde50b1ce13e8ab2a7470d58d706adedc1d))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 67bdbac ([63029a6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/63029a681ee29c45c78550c9524eeb697b6c17b3))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 716b640 ([c0c0477](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/c0c0477c0be1527b0f6539f06f0d7079111116ee))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 838fa56 ([b674dac](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b674dac69a59928cd5701ac1845a81612a284ad3))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 990373b ([a334f8a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a334f8ac78fd6132342193666683145cd557fb8b))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to ad63284 ([0f2525e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0f2525e701dfe8f810a99cc4cb7f95f67ad25765))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to c2c7b0e ([a6a2cf4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a6a2cf4f3bd503ee6a43944ed0c22fddfc09d790))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to c7231fc ([5598a32](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5598a3245c13711b18ec95760a02c0a9ed02fe4e))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to c9bbc33 ([a9c3bdb](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a9c3bdbde0dcad3a37e8222f1210a3ac8303ea1d))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to e13883b ([3350a06](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/3350a060f574f6e387541a9391ddf01a266534a5))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to e84c697 ([faa0861](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/faa086141e07ece8144ff5d24951690e86f706c8))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to eaad4f8 ([8c232f2](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8c232f2750ab7323fa8842c404b615d585c51cf7))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to ed2ffa3 ([9cdb03e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9cdb03e20668d1ca159b274658b50c141a9f6ad2))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to f5f3780 ([5989701](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/5989701c64dfc29477006874fe6eaaf22639c328))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 021bbd4 ([f5b2c77](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/f5b2c7758c04bd5e6c03862537d89a4f7aa7384b))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 0ab57a8 ([6910085](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6910085203c49a989bbb2800756e14dd00fe7050))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 152f522 ([8bcc909](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/8bcc909b7a485e0d1935ad41e5aeb09f8983a225))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 1c1f746 ([85fe842](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/85fe84298a2eb834a673a054420830e8d77ebfd5))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 23a9a54 ([6f966f6](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6f966f6838f154923e931b52250cb29a26bd0f69))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 26f5412 ([fc96503](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/fc96503b93aa8fdf38ffe9ad8d7455e98878c183))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 2d3c2ea ([0d2e080](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0d2e0800eb3afecd12935edef983ac3b0e2e7b86))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 386af8a ([b03fda1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/b03fda14c79ff30e709600979e075373995d9a53))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 38f1f53 ([560151d](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/560151d90e32cb55fe2aae56bcf8d497b3c6bcdd))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 3a459a6 ([7cc3ab1](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/7cc3ab1a2fe0a091eee0b65ebc927ca91732d5ea))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 450f262 ([d7402cf](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d7402cf8514b59a512cae81528f946d7577855cb))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 4e697bd ([e1190a7](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/e1190a7aeeedc53345f1e9a8785a28746d10f222))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 5ce47e5 ([153908e](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/153908e07bda69da0a0a7f4bb71a3a8ee15b3ae3))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 634c081 ([d201e72](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/d201e72b475cb5167f6e7196a553cb4e89df74cf))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 67bdbac ([760d6ac](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/760d6acc8594670914010dbee457f972c24e6473))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 716b640 ([94efd06](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/94efd06de52a8d957257a56c4d0bb5e42f83db2f))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 838fa56 ([6177778](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6177778867d8ef073c2b7dfdbacb817f88eb54de))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 990373b ([6985ab9](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/6985ab9489b9a9afe74443517bb44b82a333fca7))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to ad63284 ([0d27f17](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0d27f170468ef6771b3b0907859ccdbbee2bbb86))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to bb55321 ([4ef087f](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/4ef087f068a246723e4667fdbfc8d5431ede0bec))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to c2c7b0e ([0ec3681](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0ec3681da77caea68cce6dcd5ff8aeb51dc6a293))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to c7231fc ([9807fc4](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/9807fc46cc4db3dd710eb041f652cb4a0a7cbfdc))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to c9bbc33 ([0d0c5ce](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/0d0c5ceb67f82aa886dcbeab5cde30016c4b4394))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to e84c697 ([a45a9ae](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/a45a9ae6cd207235889e7e9020ee7871a1db467d))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to eaad4f8 ([65cd84a](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/65cd84aa8480c89cc2ed09554636b48291b0c309))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to ed2ffa3 ([731cf20](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/731cf20328e565a33221776fd1be655606d55d2f))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to f5f3780 ([71158cd](https://git.b4mad.industries/agentic-forges/forgejo-mcp/commit/71158cd1a803cc6b5fadfa25a5033d9230e80ffb))

## [2.30.2](https://codeberg.org/goern/forgejo-mcp/compare/v2.30.1...v2.30.2) (2026-07-13)

### :bug: Fixes

* **deps:** update dependency @fission-ai/openspec to v1.5.0 ([c3f1379](https://codeberg.org/goern/forgejo-mcp/commit/c3f13799f2869c23d7b44dc1a1d0d1eaf34fe8c9))

### :repeat: Chore

* **deps:** lock file maintenance ([c2491c9](https://codeberg.org/goern/forgejo-mcp/commit/c2491c9b2c5c3ad6c0fac744c38001ffe2da3da7))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 07bd41e ([f95f445](https://codeberg.org/goern/forgejo-mcp/commit/f95f44525cc1f8f7b133b0e375b600b2dd3479d6))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 211ba12 ([bdb1b82](https://codeberg.org/goern/forgejo-mcp/commit/bdb1b82482cf29eb31e2721fe0346f5a4a3fc71b))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 33d3baa ([533ea1d](https://codeberg.org/goern/forgejo-mcp/commit/533ea1d098cdc7ac428aed9aacaa4e6da9cf8ef7))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 593ca4c ([05f00bd](https://codeberg.org/goern/forgejo-mcp/commit/05f00bd963112e1cd401dd086511c17442c3f8b8))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 809fd66 ([1a83862](https://codeberg.org/goern/forgejo-mcp/commit/1a838628a60cceea535b1a96236491308ab6fa3e))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 8f62834 ([946b6af](https://codeberg.org/goern/forgejo-mcp/commit/946b6af58af944e2c7cee82af6b01acd83e7e734))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 9c7c855 ([7ea5166](https://codeberg.org/goern/forgejo-mcp/commit/7ea5166ad9eaef20296a06437c5200ef02f8e2d6))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to b93bfca ([02922f0](https://codeberg.org/goern/forgejo-mcp/commit/02922f061d044a761dba3b9ef7baef4c152cd7e3))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to bc61e28 ([95fc41a](https://codeberg.org/goern/forgejo-mcp/commit/95fc41af8095cf17e744a2f02acf4a345293b01a))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to e9962e0 ([6838df3](https://codeberg.org/goern/forgejo-mcp/commit/6838df32e3c08d61d38cf22cbbc093cc69db758e))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to ed1c759 ([e4f3091](https://codeberg.org/goern/forgejo-mcp/commit/e4f3091727a2bb7c791513ab9b40b2ab46abcd71))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to f2f612f ([b8dfaf7](https://codeberg.org/goern/forgejo-mcp/commit/b8dfaf7b9a3450379e8fa036c40540b4c3a8e2a8))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to fa6f3fd ([7c814fc](https://codeberg.org/goern/forgejo-mcp/commit/7c814fcc9ef071a535e28b55def21b44104b8ae4))
* **deps:** update quay.io/hummingbird/go docker tag to v1.26.5 ([d293021](https://codeberg.org/goern/forgejo-mcp/commit/d29302151a88a47875cf19a15b580dd4a4586f01))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 0f0633c ([5cb77ef](https://codeberg.org/goern/forgejo-mcp/commit/5cb77ef10871a1734b83c7cb1f18fe4c492f927f))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 1634469 ([67a0983](https://codeberg.org/goern/forgejo-mcp/commit/67a0983c27a8659fadb7819f378bfc535102d04d))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 1bc9784 ([1b40047](https://codeberg.org/goern/forgejo-mcp/commit/1b4004707ed2997fd3d556c9d83d866496123e9c))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 251a065 ([6e15a88](https://codeberg.org/goern/forgejo-mcp/commit/6e15a88b38a3b4905b3ce12a0fcdb743e3ce7fe6))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 3506056 ([278c9c1](https://codeberg.org/goern/forgejo-mcp/commit/278c9c135f0831bbd06b5906c9452626dbef5143))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 535beba ([fef1c41](https://codeberg.org/goern/forgejo-mcp/commit/fef1c41030e11ca7ae0b841401406a6eec5be24f))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 5be929c ([c4222ff](https://codeberg.org/goern/forgejo-mcp/commit/c4222ff67061fb23980d2b2a9868bc88952cc5e0))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 5c775f9 ([272604f](https://codeberg.org/goern/forgejo-mcp/commit/272604fd74b9f1ceb84cb77b711365b121f620e9))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 93d243a ([fede031](https://codeberg.org/goern/forgejo-mcp/commit/fede031793d340ebd98e4340cbc46a188aa5c1ff))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 9c4562b ([af1fc85](https://codeberg.org/goern/forgejo-mcp/commit/af1fc85b9ec61c852a7f0262141c77e9ee3f4b18))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to d1c6067 ([945abb4](https://codeberg.org/goern/forgejo-mcp/commit/945abb4ef9a35a6c63d20459967e69b0dd23344d))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to ebea8c5 ([0a84e66](https://codeberg.org/goern/forgejo-mcp/commit/0a84e667201f99289fecdfd558e48128e8da465d))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 050af63 ([c8ca1fd](https://codeberg.org/goern/forgejo-mcp/commit/c8ca1fd158164b09bd6ad44be1344248e2616850))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 1fed154 ([8c72a4d](https://codeberg.org/goern/forgejo-mcp/commit/8c72a4d9fcfd99e9c0e910b494ffe9f2bb394ef9))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 37675d1 ([c9a881f](https://codeberg.org/goern/forgejo-mcp/commit/c9a881f3d2e472742bb34db07323f7aabef0fbc3))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 4161f6f ([b8fda1d](https://codeberg.org/goern/forgejo-mcp/commit/b8fda1d86dae1ae3b01641d106d5a0f860fe20d1))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 56d0767 ([82d4e39](https://codeberg.org/goern/forgejo-mcp/commit/82d4e3913c65df4cb72db3a34abeb30bc79323a9))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to 63ebb53 ([88b864f](https://codeberg.org/goern/forgejo-mcp/commit/88b864f173ffdb10ce4d6721689caa4508e7e1d8))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to aea9ce9 ([05bfba4](https://codeberg.org/goern/forgejo-mcp/commit/05bfba49a5e6046c5826b49e029b24dd41e2109c))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to c0955ae ([a7ec963](https://codeberg.org/goern/forgejo-mcp/commit/a7ec9632f7807d408e61a8d19ed30b1e628f6353))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to d18d719 ([904a227](https://codeberg.org/goern/forgejo-mcp/commit/904a2274c0392e4725b595ddfa5b74ee9959a716))
* **deps:** update quay.io/hummingbird/go:1.26.5-builder docker digest to e1d04a2 ([9496b2f](https://codeberg.org/goern/forgejo-mcp/commit/9496b2f80759800dda3b8594f5c4047fd73836c0))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 050af63 ([dfaf375](https://codeberg.org/goern/forgejo-mcp/commit/dfaf375ca048e0c09b578ecefe27f4220eb81082))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 0f0633c ([45d0077](https://codeberg.org/goern/forgejo-mcp/commit/45d00771a8ac7969b175f404d055ebd4548f12ea))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 1634469 ([8c0bc43](https://codeberg.org/goern/forgejo-mcp/commit/8c0bc43d2c4a3fe3df9483b47993f9125456f4d1))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 1bc9784 ([8da86ba](https://codeberg.org/goern/forgejo-mcp/commit/8da86ba4d7062537a50949c6d0f4e131b810ee04))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 1fed154 ([e83090b](https://codeberg.org/goern/forgejo-mcp/commit/e83090b26fc2b8b49753ebf99204ab069e83e7bc))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 251a065 ([e39447f](https://codeberg.org/goern/forgejo-mcp/commit/e39447fc2c36190f5ecda67867d57690d616791d))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 3506056 ([3bec3ab](https://codeberg.org/goern/forgejo-mcp/commit/3bec3ab1904c7338fd5a5367dca0cd91be8d00f9))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 37675d1 ([8e911a9](https://codeberg.org/goern/forgejo-mcp/commit/8e911a9cc71e4e5dd498d892cb38eb97492d779e))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 38af991 ([0f00ea6](https://codeberg.org/goern/forgejo-mcp/commit/0f00ea6f685de6984c891cc21f2761238c8a5017))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 4161f6f ([febb744](https://codeberg.org/goern/forgejo-mcp/commit/febb74498539b26fdca863328584f2100c3a89ee))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 535beba ([a0afc4e](https://codeberg.org/goern/forgejo-mcp/commit/a0afc4e2398e577f13ab71f55c053c6033ced305))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 56d0767 ([150c3af](https://codeberg.org/goern/forgejo-mcp/commit/150c3af9991af275ac2b5aa0f8986b0259cb68f5))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 5be929c ([3f25fb6](https://codeberg.org/goern/forgejo-mcp/commit/3f25fb610e2dfbe5bd562dac60912053b8be2ac5))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 5c775f9 ([276e63c](https://codeberg.org/goern/forgejo-mcp/commit/276e63c948459728875e764c65eb41f1b15811e0))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 63ebb53 ([37e6429](https://codeberg.org/goern/forgejo-mcp/commit/37e642942896dfa3d50ef33807a4ca9447d072dc))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 6b7f751 ([cd6dceb](https://codeberg.org/goern/forgejo-mcp/commit/cd6dceb0a605ef0b5d7e1b0e6d01900c0e8ddacd))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 93d243a ([58c0f5b](https://codeberg.org/goern/forgejo-mcp/commit/58c0f5bc34b57b4a5f5ad12fa4db3e0284d9fdd3))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 9c4562b ([d41f087](https://codeberg.org/goern/forgejo-mcp/commit/d41f087b0c2797baa79039509f32ffee986ba086))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to aea9ce9 ([4789cf4](https://codeberg.org/goern/forgejo-mcp/commit/4789cf4f3062f915195b4f88256758e2111b558f))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to c0955ae ([7037031](https://codeberg.org/goern/forgejo-mcp/commit/70370313d31886488f1198e9f1df053c8a9cbdee))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to d18d719 ([ec5a3f2](https://codeberg.org/goern/forgejo-mcp/commit/ec5a3f287e5dd83f9f8fa452ac7fc1a02a263311))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to d1c6067 ([96c1c1d](https://codeberg.org/goern/forgejo-mcp/commit/96c1c1de22867abe49d6ecd12626bb5877d3ce1e))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to e1d04a2 ([57a4e20](https://codeberg.org/goern/forgejo-mcp/commit/57a4e20fdeadcbf0cdc66ac72616d42c51aa990d))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to ebea8c5 ([bf0936b](https://codeberg.org/goern/forgejo-mcp/commit/bf0936bb244b0e8336ad5a10723592d93b7ac02f))

## [2.30.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.30.0...v2.30.1) (2026-06-30)

### :bug: Fixes

* some go formatting ([16f807c](https://codeberg.org/goern/forgejo-mcp/commit/16f807cfaf589f090fb4486530a526275653614d))

### :repeat: Chore

* 📊 snapshot release download counts ([48c37ee](https://codeberg.org/goern/forgejo-mcp/commit/48c37ee060d612ba0cd742a12587c9072f34ea8b))
* 📊 snapshot release download counts ([992eb62](https://codeberg.org/goern/forgejo-mcp/commit/992eb629451498ae889ff3750e5b327a533d22cb))
* **deps:** lock file maintenance ([e70cc24](https://codeberg.org/goern/forgejo-mcp/commit/e70cc24135fcc4135158287c3cb4905f1f2b66ad))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 02ca768 ([364f6dc](https://codeberg.org/goern/forgejo-mcp/commit/364f6dc4fe73941ea2e9294bfdb7df7c87b380fe))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 3fadedf ([51e0cc0](https://codeberg.org/goern/forgejo-mcp/commit/51e0cc081f9bb05db856dd98ab6eabf5c048eb7c))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 47c4393 ([1b07403](https://codeberg.org/goern/forgejo-mcp/commit/1b07403ce998e14edcd074ea9c0b317fe2bde749))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 4a79a53 ([d95eed7](https://codeberg.org/goern/forgejo-mcp/commit/d95eed7b776fd84f196b1d79fb43cba019993a68))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 6b67691 ([e406fdb](https://codeberg.org/goern/forgejo-mcp/commit/e406fdb72e5f1976066da250a1165d9ef31fdb80))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to b9bbc03 ([29ae863](https://codeberg.org/goern/forgejo-mcp/commit/29ae863bfea620e73be3057a7c151e6713007164))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to c77b76c ([3c655e0](https://codeberg.org/goern/forgejo-mcp/commit/3c655e01e6a5b7b00d00c83cbb6e349e38ffc064))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 1dbf14b ([e40512c](https://codeberg.org/goern/forgejo-mcp/commit/e40512cb8f1fdd35e4b12e83ec9bde3a592d78c1))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 2c1f6ee ([4ac6615](https://codeberg.org/goern/forgejo-mcp/commit/4ac661571d1638ec20aaaab118e1daa0c533afc7))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 37676d9 ([6f22c6a](https://codeberg.org/goern/forgejo-mcp/commit/6f22c6a1beb4f6218aa4b1bd0a59f934a7943371))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 41c5a58 ([47da694](https://codeberg.org/goern/forgejo-mcp/commit/47da6946e5dcc63bd262e9119058621c9e75e96e))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 4b5537d ([8fae6db](https://codeberg.org/goern/forgejo-mcp/commit/8fae6dbef6bf3ff755601efbfdacf121ca35370f))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 8615652 ([4241885](https://codeberg.org/goern/forgejo-mcp/commit/4241885b18cd61fe8ba3a0c9b594e444cb44d3f2))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 9508bfe ([91f8cbb](https://codeberg.org/goern/forgejo-mcp/commit/91f8cbb3d189775ae250335c339d295c3d023e64))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to c3232e7 ([2de9295](https://codeberg.org/goern/forgejo-mcp/commit/2de929528c109496fa2821bec047a912c4c74ccf))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to d444a0c ([afaf149](https://codeberg.org/goern/forgejo-mcp/commit/afaf14990764f6ab6b9e331b2f38a0c18cc0961f))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to da4371f ([2d471e0](https://codeberg.org/goern/forgejo-mcp/commit/2d471e04c29665c92eae9edc86ae87ea3a4b05b1))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 1dbf14b ([b8de258](https://codeberg.org/goern/forgejo-mcp/commit/b8de258b50a473f75d8cdaa34a1a4ec411506206))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 2c1f6ee ([8cf823d](https://codeberg.org/goern/forgejo-mcp/commit/8cf823d9188070a3fb448bbd93ee62dd41926a81))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 37676d9 ([8f2d734](https://codeberg.org/goern/forgejo-mcp/commit/8f2d7349dcc406fcae22f91bae50e0f8a0012b6a))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 41c5a58 ([306e47b](https://codeberg.org/goern/forgejo-mcp/commit/306e47b61687a69e3c785c86d7c556af60aba329))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 4b5537d ([ae73e67](https://codeberg.org/goern/forgejo-mcp/commit/ae73e67e300b1fbd63acc8aa8cf5f35a3ebb1bc5))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 6c27dbf ([d0860b8](https://codeberg.org/goern/forgejo-mcp/commit/d0860b89127435fb78aa5f95f4a3b7b6fc767a9a))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 8615652 ([113728e](https://codeberg.org/goern/forgejo-mcp/commit/113728e1d15b234e5690cc16a40e7ec24c521856))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 9508bfe ([70fe096](https://codeberg.org/goern/forgejo-mcp/commit/70fe09675463526c55cddfd218f06821e935d8e8))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to c3232e7 ([cd45f13](https://codeberg.org/goern/forgejo-mcp/commit/cd45f134a3e665de64090d1e52a3fb5d4b9b8bf4))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to d444a0c ([e1e2502](https://codeberg.org/goern/forgejo-mcp/commit/e1e2502e96e5eca944807066b37551d6ac7b072f))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to da4371f ([b223487](https://codeberg.org/goern/forgejo-mcp/commit/b2234878c70c9590c3e8f918cf186f265f57fe1e))

## [2.30.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.29.0...v2.30.0) (2026-06-17)

### :sparkles: Features

* ✨ add OpenSpec change for repo webhook tools (Codeberg [#136](https://codeberg.org/goern/forgejo-mcp/issues/136)) ([a896b4a](https://codeberg.org/goern/forgejo-mcp/commit/a896b4a6cacaf0d7ca5f514153b0eea9ef9c5c1a))
* ✨ implement repo-webhook-tools (list/get/create/edit/delete/test tools + resources) ([fa64928](https://codeberg.org/goern/forgejo-mcp/commit/fa649287d10550da4ee53b9fa8dc7a6ac7a5b02f))
* OpenSpec planning for repo webhook tools ([f0228dd](https://codeberg.org/goern/forgejo-mcp/commit/f0228dd7daf8fecfc4053191fb501ec859894f72))

### :bug: Fixes

* 🐛 address opsx:verify findings for repo-webhook-tools ([5719888](https://codeberg.org/goern/forgejo-mcp/commit/5719888f8f60064c36412ecbec00c1e92d106245))
* 🐛 bug-hunt sweep — 9 issues across tool handlers and resources ([f3be12a](https://codeberg.org/goern/forgejo-mcp/commit/f3be12a1ba720390a8030497112a80730857fba3))
* 🐛 register webhook domain in --cli list; add showboat demo ([e84c71d](https://codeberg.org/goern/forgejo-mcp/commit/e84c71d58a13e2e5556dcfe0a22912722a010a6b))
* 🔧 apply battle-test patches C1-C7 to repo-webhook-tools artifacts ([94f5727](https://codeberg.org/goern/forgejo-mcp/commit/94f57273d51de3f73ce64e2fb627b068e6916489))
* 🚨 clear golangci-lint v2 backlog (closes bead forgejo-mcp-hc9) ([dd9116f](https://codeberg.org/goern/forgejo-mcp/commit/dd9116fbca1e44865587fca4377ad919b9344d2f))

### :memo: Documentation

* 📝 add battle-test and journal for repo-webhook-tools OpenSpec ([458e476](https://codeberg.org/goern/forgejo-mcp/commit/458e47633bf5e12951773599f306aae0b5506b96))
* 📝 link repo-webhook-tools demo from demos/README.md ([a9d74f6](https://codeberg.org/goern/forgejo-mcp/commit/a9d74f618f4e434328f93e74caf3af3a00b80240))
* 📝 refresh showboat demo output after opsx:verify fixes ([105afa6](https://codeberg.org/goern/forgejo-mcp/commit/105afa6e319044882137ccfe3e653d304e51a0af))
* 📝 tick all tasks.md checkboxes for repo-webhook-tools ([a870fa0](https://codeberg.org/goern/forgejo-mcp/commit/a870fa0fe127d86075ba44750183fa4ab7e9e3be))

### :repeat: CI

* 🚀 align tekton golangci-lint with v2 config; enforce lint ([698f0fc](https://codeberg.org/goern/forgejo-mcp/commit/698f0fc9745d32ab3fcf363460f6f5d2a906bd19))

### :repeat: Chore

* 🔥 remove golangci migration backup file (history has it) ([16dc358](https://codeberg.org/goern/forgejo-mcp/commit/16dc358acb3d65e42ab96e57e01121af82cb0efc))
* 🔧 archive repo-webhook-tools openspec change ([e23c8b3](https://codeberg.org/goern/forgejo-mcp/commit/e23c8b3b5752251e0b3799f3a83cdaf4931e5476))
* 🔧 close bead forgejo-mcp-9r4 (verified fixed in 748de51); file residue follow-up ([df21017](https://codeberg.org/goern/forgejo-mcp/commit/df21017c00710b23683edd0bf937928103c7f092))
* 🔧 migrate .golangci.yml to v2 config; drop pointless Sprintf ([59c86b6](https://codeberg.org/goern/forgejo-mcp/commit/59c86b6a40d4e07cd4d0c603aa1e6d2995e5c957))
* 🔧 stop tracking beads JSONL exports in git ([7d3fc3d](https://codeberg.org/goern/forgejo-mcp/commit/7d3fc3d008fc29927b8fa84e9a4ce903446efa0d))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to 0cded49 ([4285f71](https://codeberg.org/goern/forgejo-mcp/commit/4285f7125ac6160aa559134c8c952d0810bf1595))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to dcd72ea ([385a675](https://codeberg.org/goern/forgejo-mcp/commit/385a675e39c627b8221b3546ca0ef2376637a950))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 2057369 ([124f67e](https://codeberg.org/goern/forgejo-mcp/commit/124f67e62562381b7584615675bac33711b7f64f))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 5110b9a ([540275f](https://codeberg.org/goern/forgejo-mcp/commit/540275f0311acdeec6e0aa41bec8b39abb2a6015))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 6e77e0a ([93ee4f0](https://codeberg.org/goern/forgejo-mcp/commit/93ee4f025e9abada46577fb6a92ed8f093d889d0))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to cc03ec2 ([34d31e3](https://codeberg.org/goern/forgejo-mcp/commit/34d31e30fe90a91f2813593da7cb261f5a85f0ff))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to e6d96a9 ([6da9ada](https://codeberg.org/goern/forgejo-mcp/commit/6da9ada13f2ded39c529df431eed1a251e0fa1b3))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 2057369 ([3c64cc7](https://codeberg.org/goern/forgejo-mcp/commit/3c64cc7a8a477b62ed08c3cde974911df1b18af2))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 5110b9a ([c94019e](https://codeberg.org/goern/forgejo-mcp/commit/c94019e36c9df6cf5b256565a7a102210fbddaaa))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to cc03ec2 ([2476e5a](https://codeberg.org/goern/forgejo-mcp/commit/2476e5ac214fc4b96b2c692be9431af44f90595e))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to e6d96a9 ([4d50bb5](https://codeberg.org/goern/forgejo-mcp/commit/4d50bb5859cc68c687c39d0f0e3a698ff12ca6a4))
* little updates ([4879140](https://codeberg.org/goern/forgejo-mcp/commit/48791400698c8d323b7bdaa872a3653479f3335d))

## [2.29.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.28.0...v2.29.0) (2026-06-10)

### :sparkles: Features

* ✨ add whitelist params to edit_branch_protection ([cd190ed](https://codeberg.org/goern/forgejo-mcp/commit/cd190edfd019e16af7dcbd556bdc21680ea334aa))
* ✨ label CRUD tools and resource-templates (closes [#190](https://codeberg.org/goern/forgejo-mcp/issues/190)) ([6c7e0fe](https://codeberg.org/goern/forgejo-mcp/commit/6c7e0fe53d654f018a32f00dc52df52e1f0d709b)), closes [#rrggbb](https://codeberg.org/goern/forgejo-mcp/issues/rrggbb)

### :bug: Fixes

* **deps:** update dependency @fission-ai/openspec to v1.4.0 ([78cb277](https://codeberg.org/goern/forgejo-mcp/commit/78cb277ca9127148bea0481c1b3727d0911c667a))
* **deps:** update dependency @fission-ai/openspec to v1.4.1 ([3e4eaaf](https://codeberg.org/goern/forgejo-mcp/commit/3e4eaaf47f58719375b488b2a896366482f1e53c))

### :memo: Documentation

* 🏷️ register 'RFC - Request For Comments' label ([f7a2591](https://codeberg.org/goern/forgejo-mcp/commit/f7a2591ef13cfd48bef2d04e7a555aa36c54b871)), closes [#0e8a16](https://codeberg.org/goern/forgejo-mcp/issues/0e8a16)
* 📝 add label-management showboat demo + README index entry ([bc3f3db](https://codeberg.org/goern/forgejo-mcp/commit/bc3f3dbdec5d12014964e275b25f2dd4f6bf5667))
* 📝 add OpenSpec change for wiki support via direct API ([aa6fd2b](https://codeberg.org/goern/forgejo-mcp/commit/aa6fd2b235b3411ad7fbeb28617ba24aba8a210e)), closes [#32](https://codeberg.org/goern/forgejo-mcp/issues/32)
* 📝 apply convergence-round refinements to add-wiki-support ([de6229d](https://codeberg.org/goern/forgejo-mcp/commit/de6229d97303eda02cebd3774052278fdbc13f58)), closes [#32](https://codeberg.org/goern/forgejo-mcp/issues/32)
* 📝 harden add-wiki-support spec via adversarial debate ([62c5424](https://codeberg.org/goern/forgejo-mcp/commit/62c5424c1dcc53e752a119e8d0af0c80a6a07c1c)), closes [#32](https://codeberg.org/goern/forgejo-mcp/issues/32)
* 📝 mark label-crud tasks done; update README + AGENTS docs ([db1bf44](https://codeberg.org/goern/forgejo-mcp/commit/db1bf441a5f9112f25c2ab163b50d96c4619b483)), closes [#190](https://codeberg.org/goern/forgejo-mcp/issues/190)
* 📝 OpenSpec change label-crud (label CRUD tools + label resources) ([ca69d3b](https://codeberg.org/goern/forgejo-mcp/commit/ca69d3b196f94a5ccf722b134db74a657c19d206)), closes [#190](https://codeberg.org/goern/forgejo-mcp/issues/190) [#190](https://codeberg.org/goern/forgejo-mcp/issues/190)
* 📝 third-pass survival check refinements for add-wiki-support ([aad9b36](https://codeberg.org/goern/forgejo-mcp/commit/aad9b361db2607aeb46d5c404466df6d67a8df7a)), closes [#32](https://codeberg.org/goern/forgejo-mcp/issues/32)

### :repeat: Chore

* ✨ add opsx sync/verify commands and update openspec skills ([af66960](https://codeberg.org/goern/forgejo-mcp/commit/af669600a4b2e4ab23101d83a294f07382d9e6eb))
* 📊 snapshot release download counts ([0ba6b83](https://codeberg.org/goern/forgejo-mcp/commit/0ba6b838bb96a260fc9a56dcd10b89239f9165c4))
* 📊 snapshot release download counts ([d0e1833](https://codeberg.org/goern/forgejo-mcp/commit/d0e1833615e27ebf24198fc22f97ddf1ace41f1a))
* 📊 snapshot release download counts ([27b6933](https://codeberg.org/goern/forgejo-mcp/commit/27b6933088be95b3c05857ae0b87a272d77b9923))
* 📊 snapshot release download counts ([c10b700](https://codeberg.org/goern/forgejo-mcp/commit/c10b700608fa45b4b5c4bd91a43266293d6200b2))
* 📊 snapshot release download counts ([a0b298c](https://codeberg.org/goern/forgejo-mcp/commit/a0b298cd5f279cf86d872a5e9749f17f66ba48f2))
* 📊 snapshot release download counts ([d213a97](https://codeberg.org/goern/forgejo-mcp/commit/d213a97f30d5d4e0cc12dd49b9e1330b7776672d))
* 🔧 automerge non-major container image updates ([9f9dbaf](https://codeberg.org/goern/forgejo-mcp/commit/9f9dbafae247a21fe3bb00f1eee46596e86402af))
* 🔧 switch to GPL-3.0, update config and dev rules ([3e265ea](https://codeberg.org/goern/forgejo-mcp/commit/3e265ea5e953459272c99e305fdc00111eb16cc2))
* 🔧 update beads issue tracker state ([00221ef](https://codeberg.org/goern/forgejo-mcp/commit/00221efb1ad49c00616df21bf957f37341922b19))
* **deps:** lock file maintenance ([d44e2b0](https://codeberg.org/goern/forgejo-mcp/commit/d44e2b0702c98e90e8eac599dbb7c4e09efbdd40))
* **deps:** update quay.io/hummingbird/core-runtime:2.42 docker digest to a71de5c ([9eff781](https://codeberg.org/goern/forgejo-mcp/commit/9eff781d1866b053ac0865e52d43c0970ca33497))
* **deps:** update quay.io/hummingbird/go docker tag to v1.26.4 ([eb66d14](https://codeberg.org/goern/forgejo-mcp/commit/eb66d149d9a0729b0e814f78a98b1bec16139086))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 1aaf9b3 ([dfb6ee3](https://codeberg.org/goern/forgejo-mcp/commit/dfb6ee37f63270afd052806485129d297c032213))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 218c841 ([ff9786e](https://codeberg.org/goern/forgejo-mcp/commit/ff9786edd6b24c8b3f5a2aba742a7fb6bdfd7a6b))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 3828e50 ([73e4587](https://codeberg.org/goern/forgejo-mcp/commit/73e4587d012e55af601e964c8f953400c25b149b))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 4333774 ([801ecbc](https://codeberg.org/goern/forgejo-mcp/commit/801ecbc98ac007a5fec8d8912171dd3154fdbe91))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to 5f0d472 ([1ece055](https://codeberg.org/goern/forgejo-mcp/commit/1ece055b86f25379247ebd77a4a0ca422278bce8))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to b3a5ba1 ([1e3e805](https://codeberg.org/goern/forgejo-mcp/commit/1e3e80530419dea121ae5226c5edd36720f62bef))
* **deps:** update quay.io/hummingbird/go:1.26.4-builder docker digest to cdef296 ([6aaea12](https://codeberg.org/goern/forgejo-mcp/commit/6aaea1269047e214dee9b350ee7d8bb67a6e5f6f))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 1aaf9b3 ([366ffed](https://codeberg.org/goern/forgejo-mcp/commit/366ffed351d61faacd65c57d19bd3c8ccbe81886))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 218c841 ([e7eb2d1](https://codeberg.org/goern/forgejo-mcp/commit/e7eb2d17af596083c95c00022769154a13ab0b2f))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 3e54930 ([9938dc3](https://codeberg.org/goern/forgejo-mcp/commit/9938dc348a943f35b73700e054a581dee79b4a97))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 4333774 ([5861913](https://codeberg.org/goern/forgejo-mcp/commit/5861913b167d64c1dd7058b4fdef733b78f7ad61))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to b312927 ([68d38d7](https://codeberg.org/goern/forgejo-mcp/commit/68d38d7b7e2d83d97a2ea3aac66d3c1ef485c433))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to b3a5ba1 ([bec9422](https://codeberg.org/goern/forgejo-mcp/commit/bec9422abea705363dd0627fd46ce54f4017f6d4))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to cdef296 ([9cffae6](https://codeberg.org/goern/forgejo-mcp/commit/9cffae6f390b110c98eba5bcad201e47b28230c9))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to dd39528 ([539d7af](https://codeberg.org/goern/forgejo-mcp/commit/539d7af64c55f59726278fe4d2cd712781a21dca))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to f7764ee ([71b14f0](https://codeberg.org/goern/forgejo-mcp/commit/71b14f0ae0812c98f8f65e6dde25c021a2b6cd1e))

## [2.28.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.27.0...v2.28.0) (2026-06-02)

### :sparkles: Features

* ✨ branch protection edit — push/merge/approvals whitelists ([3259301](https://codeberg.org/goern/forgejo-mcp/commit/3259301669c5219363418ba3beb88b8097b8d948))

### :bug: Fixes

* 🐛 push image version tag directly, never delete a staging tag ([748de51](https://codeberg.org/goern/forgejo-mcp/commit/748de5102d71ab196cf34c3a40b9cda6dbca8e80))

### :repeat: CI

* 🚀 track-downloads pushes via PR + auto-merge (main is protected) ([ffbc8d8](https://codeberg.org/goern/forgejo-mcp/commit/ffbc8d82964022aa830fe7937a1ec1b085c0378b))
* 🚀 track-downloads schedules auto-merge when checks are required ([e5ffd8e](https://codeberg.org/goern/forgejo-mcp/commit/e5ffd8e8dfbd289e265b712ba37f0f6198e04fef)), closes [#249](https://codeberg.org/goern/forgejo-mcp/issues/249)

### :repeat: Chore

* 📊 snapshot release download counts ([2e3bd30](https://codeberg.org/goern/forgejo-mcp/commit/2e3bd30bc7a0068e3786fa76913a323d7e1b7a35))

## [2.27.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.26.0...v2.27.0) (2026-06-02)

### :sparkles: Features

* ✨ branch protection management — CRUD tools + forgejo:// resources (uc6) ([0826172](https://codeberg.org/goern/forgejo-mcp/commit/0826172c239b154bacdb77dce6550387295c3927)), closes [#195](https://codeberg.org/goern/forgejo-mcp/issues/195)
* ✨ branch protection management — CRUD tools + forgejo:// resources (uc6) ([#196](https://codeberg.org/goern/forgejo-mcp/issues/196)) ([70765bc](https://codeberg.org/goern/forgejo-mcp/commit/70765bcfdfc9944e82f93451ff8f9e5a9a2cd681))
* ✨ build and publish signed OCI image on tag release ([bdfd968](https://codeberg.org/goern/forgejo-mcp/commit/bdfd968f7360df1d8ed5a2d1d4003d3a36aad3b4))
* 📊 daily release-download tracking + Chart.js dashboard ([c6bdcfa](https://codeberg.org/goern/forgejo-mcp/commit/c6bdcfadb39e57d9bd5dd20aaa6dc223589a60c9))

### :bug: Fixes

* 🐛 avoid SIGPIPE (exit 141) capturing buildah image id ([e1092ce](https://codeberg.org/goern/forgejo-mcp/commit/e1092cec492d1b53268f6487f314741f65140de9))
* 🐛 Forgejo push auth — token as userinfo, not x-access-token ([9df82c8](https://codeberg.org/goern/forgejo-mcp/commit/9df82c8134fbb3f48233f5c5576daddb6190c575))
* 🐛 serialize build-image after goreleaser to prevent PVC contention ([5dc1a18](https://codeberg.org/goern/forgejo-mcp/commit/5dc1a18fe476966e4cf2fe5c1ea1ffb1643a8fbb))
* 🐛 skip :latest image promotion for pre-release tags ([596527e](https://codeberg.org/goern/forgejo-mcp/commit/596527e601cb9241ec161b05cb0d08282cd9e93e))
* 💚 POSIX sh for runner — no bash in pod image (shell: sh, drop pipefail/herestrings) ([976b245](https://codeberg.org/goern/forgejo-mcp/commit/976b24549df5e0f8545d3c41ba7456094fc8405d))
* 💚 respect XDG/HOME — writable dir for git config on read-only pod FS ([b83fcde](https://codeberg.org/goern/forgejo-mcp/commit/b83fcde85d6b19a60abc58aff511d8bc30d521fd))
* 💚 run in own pod image — drop container:, manual clone, distro-agnostic deps ([16a7000](https://codeberg.org/goern/forgejo-mcp/commit/16a7000932e1bad52eb8c300002707e258bd80a3))
* 💚 run track-downloads on codeberg-runner-openshift (docker label unavailable) ([d1b0f79](https://codeberg.org/goern/forgejo-mcp/commit/d1b0f798c3a4ee40d0c84f145b4b9f1eabd5c255))
* 💚 use ubuntu-latest runner label ([781c32f](https://codeberg.org/goern/forgejo-mcp/commit/781c32f7ca92832f375b174ff3a45ad3912a1cf8))
* 📝 point README artifact-key fetch at renamed cosign-signing-key-artifacts.pub ([c0f6595](https://codeberg.org/goern/forgejo-mcp/commit/c0f6595aa5ee66ae0bfd8fcc0150f732b1fc2193))
* 📝 point README artifact-key fetch at renamed cosign-signing-key-artifacts.pub ([#194](https://codeberg.org/goern/forgejo-mcp/issues/194)) ([2c84eed](https://codeberg.org/goern/forgejo-mcp/commit/2c84eed0bea213734c043f944b550a2c7ec8dd5f))
* 🔒️ reject bare tokens in stateless HTTP auth ([63e1624](https://codeberg.org/goern/forgejo-mcp/commit/63e16242a3b634c5320afbaef2dd6625c7cfdb39))
* 🔒️ resolve goern push token for cosign in image sign + SBOM tasks ([2a0db63](https://codeberg.org/goern/forgejo-mcp/commit/2a0db63027c7c9f95fa9ce9aed2d69b9127aca06))
* 🔒️ sign SBOM via cosign attest (replace deprecated attach sbom) ([560e375](https://codeberg.org/goern/forgejo-mcp/commit/560e37523512e79b6658ddec50a5128f5bf0931c)), closes [sigstore/cosign#2755](https://codeberg.org/sigstore/cosign/issues/2755)
* 🔥 remove ephemeral :build-tmp tag after promotion ([f026f8c](https://codeberg.org/goern/forgejo-mcp/commit/f026f8c30ff575ab654ab532e482fcf9f87c1691))

### :memo: Documentation

* ✏️ stamp showboat demo provenance with PR [#193](https://codeberg.org/goern/forgejo-mcp/issues/193) ([120b0f0](https://codeberg.org/goern/forgejo-mcp/commit/120b0f0e6fd6b02bf7529bff51283f9327689677))
* 📝 archive branch-protection-management + co-locate demo (uc6) ([88cd866](https://codeberg.org/goern/forgejo-mcp/commit/88cd866d0f8be50241ef9ecb3c56b4d058b77afd))
* 📝 archive branch-protection-management + co-locate demo (uc6) ([#197](https://codeberg.org/goern/forgejo-mcp/issues/197)) ([0fbfe56](https://codeberg.org/goern/forgejo-mcp/commit/0fbfe567ccdf2b40b65616170af7928e79b1e5d9))
* 📝 archive signed-sbom-attestation + showboat demo (release-tools-image) ([6311de0](https://codeberg.org/goern/forgejo-mcp/commit/6311de072196fcf43193cf57ce15e70585d49665)), closes [#189](https://codeberg.org/goern/forgejo-mcp/issues/189)
* 📝 archive signed-sbom-attestation + showboat demo (release-tools-image) ([#193](https://codeberg.org/goern/forgejo-mcp/issues/193)) ([e5edfe6](https://codeberg.org/goern/forgejo-mcp/commit/e5edfe6719439e7c3c587cf399691fc19098ae2d))
* 📝 archive stateless-http-auth change, sync spec ([f107ca3](https://codeberg.org/goern/forgejo-mcp/commit/f107ca364aab54dd8d8817e3e52a19fd4fb22efa))
* 📝 openspec change — branch protection management (branch-protection capability) ([6312bd2](https://codeberg.org/goern/forgejo-mcp/commit/6312bd2775700cfc035b2361f0fff524c71e23a4))
* 📝 openspec change — branch protection management (branch-protection capability) ([#195](https://codeberg.org/goern/forgejo-mcp/issues/195)) ([1b994fb](https://codeberg.org/goern/forgejo-mcp/commit/1b994fbe667d90326aaa0e9b1b03a8797a7af2ca))
* 📝 openspec change — signed SBOM attestation (release-tools-image) ([5207bd9](https://codeberg.org/goern/forgejo-mcp/commit/5207bd9282ab3e57dad61cddb219ca326320354a)), closes [sigstore/cosign#2755](https://codeberg.org/sigstore/cosign/issues/2755)
* 📝 openspec change — signed SBOM attestation (release-tools-image) ([#189](https://codeberg.org/goern/forgejo-mcp/issues/189)) ([7b85ba4](https://codeberg.org/goern/forgejo-mcp/commit/7b85ba42f43d715ae219b89ff446bf1cb90b141a))
* 📝 retarget showboat skill from spellkave to forgejo-mcp ([1e017ef](https://codeberg.org/goern/forgejo-mcp/commit/1e017ef2609cdb23d1d524d8d32e0ec580174c65))
* 📝 showboat demo for branch protection (uc6) — token-free ([3e5dad4](https://codeberg.org/goern/forgejo-mcp/commit/3e5dad455ed4d5a6768c7fa5628766cc65b9d8c2))

### :zap: Refactor

* ♻️ hardcode repo+branch in push, drop GITHUB_* runner vars ([2770e79](https://codeberg.org/goern/forgejo-mcp/commit/2770e79b98afe0563762cb789f4b2e9802172281))

### :repeat: CI

* ⏭️ skip on-pull-request pipeline for docs-only PRs ([#180](https://codeberg.org/goern/forgejo-mcp/issues/180)) ([03e58ea](https://codeberg.org/goern/forgejo-mcp/commit/03e58ea45f86c53aee2d09ef456efe4501b671ec))
* 🚀 enforce check-demos in PaC and pre-commit ([cb6f657](https://codeberg.org/goern/forgejo-mcp/commit/cb6f6576443c9fa3f1be4972e7dee7b1d061a77c))
* 🚀 track-downloads pushes via PR + auto-merge (main is protected) ([b36d097](https://codeberg.org/goern/forgejo-mcp/commit/b36d097dd4db5b7f660a5d131598020e919c4a74))

### :repeat: Chore

* 📊 snapshot release download counts ([ef6db22](https://codeberg.org/goern/forgejo-mcp/commit/ef6db2257504c377fa87a41697fb02726a7f3be7))
* 📊 snapshot release download counts ([01e29f1](https://codeberg.org/goern/forgejo-mcp/commit/01e29f12792fecc34f951ea0cae20e643535467f))
* 🔖 close bead forgejo-mcp-5zy (download tracking shipped) ([0df01c2](https://codeberg.org/goern/forgejo-mcp/commit/0df01c2797aaeaa9a9205f162580071a2785c6d0))
* 🔖 sync beads jsonl ([da794b0](https://codeberg.org/goern/forgejo-mcp/commit/da794b0942da8def1b8cda7917fdb28da333b3e8))
* 🔖 track bead forgejo-mcp-3ph for wiki OpenSpec ([f6596bf](https://codeberg.org/goern/forgejo-mcp/commit/f6596bfbabdfd42573831da9d46ef115ce6ad78b))
* 🔖 track bead forgejo-mcp-5zy (release download analytics) ([7c9c182](https://codeberg.org/goern/forgejo-mcp/commit/7c9c182f03359b150b4c21287f93528759f6fb5d))
* 🔖 track bead forgejo-mcp-dn0 (OCI image release pipeline) ([33e4eba](https://codeberg.org/goern/forgejo-mcp/commit/33e4eba871324a7a951b54a63664c7e69e670564))
* 🔖 track bead forgejo-mcp-fd6 (label tools + resource templates) ([03633b3](https://codeberg.org/goern/forgejo-mcp/commit/03633b38016327d416b64489045ea71f5cda5951))
* 🔧 add bead forgejo-mcp-8if (merge [#185](https://codeberg.org/goern/forgejo-mcp/issues/185), finish smoke tests, archive) ([0008cb3](https://codeberg.org/goern/forgejo-mcp/commit/0008cb331181fdcda1a7a18ec461bbbe9a78d78f))
* 🔧 add make check-demos target ([4bae972](https://codeberg.org/goern/forgejo-mcp/commit/4bae9727c1540d4f5e96b89c3cb2e1e8a2618e32))
* 🔧 add openspec verify-change and sync-specs skills ([8614964](https://codeberg.org/goern/forgejo-mcp/commit/861496497a174f9afa8e789aa3bb5d729920e17e))
* 🔧 add OWNERS for Pipelines as Code CI authorization ([f268f8d](https://codeberg.org/goern/forgejo-mcp/commit/f268f8daad2420090da12f53d2102a116eb652b4)), closes [#178](https://codeberg.org/goern/forgejo-mcp/issues/178)
* 🔧 add showboat skill (spec-linked demo artifact convention) ([890c1ec](https://codeberg.org/goern/forgejo-mcp/commit/890c1ec8a0aa96b6f502d838f9b3b6e517da18d6))
* 🔧 add verify-and-journal wrapper script for OpenSpec SQI ([a900db0](https://codeberg.org/goern/forgejo-mcp/commit/a900db049df1933fdf38901a7bcf5cbba9cdcee6))
* 🔧 close forgejo-mcp-dn0 (OCI image publish) ([7d51b76](https://codeberg.org/goern/forgejo-mcp/commit/7d51b76408caefce363896d456f3bd1a29370b1b))
* 🔧 close forgejo-mcp-o5b (:latest gating) ([6f9cc57](https://codeberg.org/goern/forgejo-mcp/commit/6f9cc577d9eda7b37fba80ab7b0a94c92c02c1e7))
* 🔧 prefix all .tekton PipelineRun names with forgejo-mcp- ([b12dd07](https://codeberg.org/goern/forgejo-mcp/commit/b12dd07410a9ad54ec2d0f9742c477b7c78801bd))
* 🔧 track follow-up issues for image latest-tag + SBOM attest ([a0e7ab3](https://codeberg.org/goern/forgejo-mcp/commit/a0e7ab3d554b95ce6465553399dc885d8048fb20))
* 🔧 wire up just check-demos anchored-demo checker ([15cd115](https://codeberg.org/goern/forgejo-mcp/commit/15cd1153e3b49e20d316ed4b942c5dc65fcae02f))
* 🗂️ bd claim 0zl (README artifact-key rename) ([78ab25b](https://codeberg.org/goern/forgejo-mcp/commit/78ab25b6424684df08821159b9f59538798b8e66))
* 🗂️ bd close 0zl (merged [#194](https://codeberg.org/goern/forgejo-mcp/issues/194), README artifact-key fixed) ([d5d84cb](https://codeberg.org/goern/forgejo-mcp/commit/d5d84cbe89dcad1e4e000e57e4aa1fe4a051798a))
* 🗂️ bd close 3y1 (merged [#193](https://codeberg.org/goern/forgejo-mcp/issues/193), signed-sbom-attestation archived) ([8078ce5](https://codeberg.org/goern/forgejo-mcp/commit/8078ce5d00bf506cf2ce793adb0a0255c299019d))
* 🗂️ bd close aa6 (cosign attest migration) + file 3y1 spec follow-up ([fd7fdd5](https://codeberg.org/goern/forgejo-mcp/commit/fd7fdd5d258f63c017b82885be996c8cc81de2a1))
* 🗂️ bd close fd6 (label CRUD issue [#190](https://codeberg.org/goern/forgejo-mcp/issues/190) prepared) ([0e6b5c6](https://codeberg.org/goern/forgejo-mcp/commit/0e6b5c6b433b946e46d198ca9d7714625e2309e5))
* 🗂️ bd close k5f (extend [#136](https://codeberg.org/goern/forgejo-mcp/issues/136) scope to webhook resource-templates) ([86d95da](https://codeberg.org/goern/forgejo-mcp/commit/86d95da7c50c58256b0171a3553c112d51a6b965))
* 🗂️ bd close uc6 (branch protection shipped [#195](https://codeberg.org/goern/forgejo-mcp/issues/195)/[#196](https://codeberg.org/goern/forgejo-mcp/issues/196)/[#197](https://codeberg.org/goern/forgejo-mcp/issues/197)) ([313e1cb](https://codeberg.org/goern/forgejo-mcp/commit/313e1cb6011d2bc42c41ccd4183a8a6de5cccb9b))
* 🗂️ bd file 773 (label-crud openspec impl, PR [#192](https://codeberg.org/goern/forgejo-mcp/issues/192)) ([dedc5b5](https://codeberg.org/goern/forgejo-mcp/commit/dedc5b5507791470a0790dce511d6c21a9812e6c))
* 🗂️ bd file tcy (CLI resource-read parity, Codeberg [#191](https://codeberg.org/goern/forgejo-mcp/issues/191)) ([5a5d921](https://codeberg.org/goern/forgejo-mcp/commit/5a5d921cab9337e5848edd4bf39fa1ba145ec186))
* 🗂️ bd update 3y1 (signed-sbom archived; file 0zl README §4 key-rename follow-up) ([8989dd4](https://codeberg.org/goern/forgejo-mcp/commit/8989dd4ff3c5baa1c167f002790d4c5a5e0d211d))
* 🗂️ bd update 773 (label-crud debate outcome: delete_mode enum, repo-prefixed names, org URI) ([7b2a16e](https://codeberg.org/goern/forgejo-mcp/commit/7b2a16e151320b9c54cef24e9345e4c9dab0f697))
* 🗂️ bd update 773 (label-crud scope: org CRUD + safe delete) ([caa1708](https://codeberg.org/goern/forgejo-mcp/commit/caa170805831c77e5179dd9e729f04e132126a1b))
* 🗂️ bd update uc6 (branch-protection openspec proposed) ([05731b0](https://codeberg.org/goern/forgejo-mcp/commit/05731b0b066e895f5affc18f775ad8a941de2fde))
* 🗂️ track PR [#189](https://codeberg.org/goern/forgejo-mcp/issues/189) on bd-3y1 (signed SBOM openspec change) ([7234a08](https://codeberg.org/goern/forgejo-mcp/commit/7234a081db30ac4f126c6850789b7199fa1ada2d))
* 🗃️ sync beads state (close vbz, add hxv) ([daf834b](https://codeberg.org/goern/forgejo-mcp/commit/daf834b392336466b22bbb8ac4ac668b1af48dd9))
* **deps:** lock file maintenance ([d5f0e1d](https://codeberg.org/goern/forgejo-mcp/commit/d5f0e1d7fad395bed3ff93ea574321f17303f294))
* **deps:** update quay.io/hummingbird/go:1.26.3-builder docker digest to 8701cf6 ([a7b46f7](https://codeberg.org/goern/forgejo-mcp/commit/a7b46f7cb8a782066627d52fb41063ac2979d26c))
* **deps:** update quay.io/hummingbird/go:1.26.3-builder docker digest to 9523912 ([6ffa142](https://codeberg.org/goern/forgejo-mcp/commit/6ffa142c635f441bf6d21ea321b96c575a0a8f82))
* **deps:** update registry.access.redhat.com/hi/go:1.26.3-builder docker digest to ca7aa43 ([874e9a4](https://codeberg.org/goern/forgejo-mcp/commit/874e9a47d24fbd409162ee97de61d648bc6fa31e))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 8701cf6 ([247d64f](https://codeberg.org/goern/forgejo-mcp/commit/247d64fde285e96a3f0ced6e72228b332c14efd5))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 9523912 ([7279457](https://codeberg.org/goern/forgejo-mcp/commit/7279457d4f1f2c676130b684c5bf327b8289108e))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to ca7aa43 ([004a28c](https://codeberg.org/goern/forgejo-mcp/commit/004a28c849a38a471b2ac042b9ddb329ed1ef494))
* migrated to a project of it's own: https://codeberg.org/goern/beads-tv ([f61e858](https://codeberg.org/goern/forgejo-mcp/commit/f61e8588668e720beb3f0dfc01069699c5c9d352))
* **release:** 2.27.0-alpha.1 ([3914fbe](https://codeberg.org/goern/forgejo-mcp/commit/3914fbe20a9fd124f956e1274fb447b0c9e56f3a))

## [2.27.0-alpha.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.26.0...v2.27.0-alpha.1) (2026-06-01)

### :sparkles: Features

* ✨ build and publish signed OCI image on tag release ([bdfd968](https://codeberg.org/goern/forgejo-mcp/commit/bdfd968f7360df1d8ed5a2d1d4003d3a36aad3b4))
* 📊 daily release-download tracking + Chart.js dashboard ([c6bdcfa](https://codeberg.org/goern/forgejo-mcp/commit/c6bdcfadb39e57d9bd5dd20aaa6dc223589a60c9))

### :bug: Fixes

* 🐛 Forgejo push auth — token as userinfo, not x-access-token ([9df82c8](https://codeberg.org/goern/forgejo-mcp/commit/9df82c8134fbb3f48233f5c5576daddb6190c575))
* 💚 POSIX sh for runner — no bash in pod image (shell: sh, drop pipefail/herestrings) ([976b245](https://codeberg.org/goern/forgejo-mcp/commit/976b24549df5e0f8545d3c41ba7456094fc8405d))
* 💚 respect XDG/HOME — writable dir for git config on read-only pod FS ([b83fcde](https://codeberg.org/goern/forgejo-mcp/commit/b83fcde85d6b19a60abc58aff511d8bc30d521fd))
* 💚 run in own pod image — drop container:, manual clone, distro-agnostic deps ([16a7000](https://codeberg.org/goern/forgejo-mcp/commit/16a7000932e1bad52eb8c300002707e258bd80a3))
* 💚 run track-downloads on codeberg-runner-openshift (docker label unavailable) ([d1b0f79](https://codeberg.org/goern/forgejo-mcp/commit/d1b0f798c3a4ee40d0c84f145b4b9f1eabd5c255))
* 💚 use ubuntu-latest runner label ([781c32f](https://codeberg.org/goern/forgejo-mcp/commit/781c32f7ca92832f375b174ff3a45ad3912a1cf8))

### :zap: Refactor

* ♻️ hardcode repo+branch in push, drop GITHUB_* runner vars ([2770e79](https://codeberg.org/goern/forgejo-mcp/commit/2770e79b98afe0563762cb789f4b2e9802172281))

### :repeat: CI

* ⏭️ skip on-pull-request pipeline for docs-only PRs ([#180](https://codeberg.org/goern/forgejo-mcp/issues/180)) ([03e58ea](https://codeberg.org/goern/forgejo-mcp/commit/03e58ea45f86c53aee2d09ef456efe4501b671ec))

### :repeat: Chore

* 📊 snapshot release download counts ([ef6db22](https://codeberg.org/goern/forgejo-mcp/commit/ef6db2257504c377fa87a41697fb02726a7f3be7))
* 📊 snapshot release download counts ([01e29f1](https://codeberg.org/goern/forgejo-mcp/commit/01e29f12792fecc34f951ea0cae20e643535467f))
* 🔖 close bead forgejo-mcp-5zy (download tracking shipped) ([0df01c2](https://codeberg.org/goern/forgejo-mcp/commit/0df01c2797aaeaa9a9205f162580071a2785c6d0))
* 🔖 sync beads jsonl ([da794b0](https://codeberg.org/goern/forgejo-mcp/commit/da794b0942da8def1b8cda7917fdb28da333b3e8))
* 🔖 track bead forgejo-mcp-3ph for wiki OpenSpec ([f6596bf](https://codeberg.org/goern/forgejo-mcp/commit/f6596bfbabdfd42573831da9d46ef115ce6ad78b))
* 🔖 track bead forgejo-mcp-5zy (release download analytics) ([7c9c182](https://codeberg.org/goern/forgejo-mcp/commit/7c9c182f03359b150b4c21287f93528759f6fb5d))
* 🔖 track bead forgejo-mcp-dn0 (OCI image release pipeline) ([33e4eba](https://codeberg.org/goern/forgejo-mcp/commit/33e4eba871324a7a951b54a63664c7e69e670564))
* 🔖 track bead forgejo-mcp-fd6 (label tools + resource templates) ([03633b3](https://codeberg.org/goern/forgejo-mcp/commit/03633b38016327d416b64489045ea71f5cda5951))
* 🔧 add openspec verify-change and sync-specs skills ([8614964](https://codeberg.org/goern/forgejo-mcp/commit/861496497a174f9afa8e789aa3bb5d729920e17e))
* 🔧 add OWNERS for Pipelines as Code CI authorization ([f268f8d](https://codeberg.org/goern/forgejo-mcp/commit/f268f8daad2420090da12f53d2102a116eb652b4)), closes [#178](https://codeberg.org/goern/forgejo-mcp/issues/178)
* 🔧 add verify-and-journal wrapper script for OpenSpec SQI ([a900db0](https://codeberg.org/goern/forgejo-mcp/commit/a900db049df1933fdf38901a7bcf5cbba9cdcee6))
* 🔧 close forgejo-mcp-dn0 (OCI image publish) ([7d51b76](https://codeberg.org/goern/forgejo-mcp/commit/7d51b76408caefce363896d456f3bd1a29370b1b))
* 🗃️ sync beads state (close vbz, add hxv) ([daf834b](https://codeberg.org/goern/forgejo-mcp/commit/daf834b392336466b22bbb8ac4ac668b1af48dd9))
* **deps:** lock file maintenance ([d5f0e1d](https://codeberg.org/goern/forgejo-mcp/commit/d5f0e1d7fad395bed3ff93ea574321f17303f294))
* **deps:** update quay.io/hummingbird/go:1.26.3-builder docker digest to 8701cf6 ([a7b46f7](https://codeberg.org/goern/forgejo-mcp/commit/a7b46f7cb8a782066627d52fb41063ac2979d26c))
* **deps:** update registry.access.redhat.com/hi/go:1.26.3-builder docker digest to ca7aa43 ([874e9a4](https://codeberg.org/goern/forgejo-mcp/commit/874e9a47d24fbd409162ee97de61d648bc6fa31e))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 8701cf6 ([247d64f](https://codeberg.org/goern/forgejo-mcp/commit/247d64fde285e96a3f0ced6e72228b332c14efd5))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to ca7aa43 ([004a28c](https://codeberg.org/goern/forgejo-mcp/commit/004a28c849a38a471b2ac042b9ddb329ed1ef494))
* migrated to a project of it's own: https://codeberg.org/goern/beads-tv ([f61e858](https://codeberg.org/goern/forgejo-mcp/commit/f61e8588668e720beb3f0dfc01069699c5c9d352))

## [2.26.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.25.1...v2.26.0) (2026-05-28)

### :sparkles: Features

* ✨ enable Tekton Chains SLSA v1.0 provenance for release-tools image ([3125eec](https://codeberg.org/goern/forgejo-mcp/commit/3125eec711774c80531f2735f6442d7543d88a43))
* ✨ focus mode — card click highlights dep-chain in subway map ([8fc1e75](https://codeberg.org/goern/forgejo-mcp/commit/8fc1e75376f52b0f203a2958b653f291ae041f1f))
* ✨ MCP resource templates — slice 3 (commit status) ([52b19ac](https://codeberg.org/goern/forgejo-mcp/commit/52b19ac273edf896a87b42bd6da8e287324ecf00))
* ✨ MCP resource templates — slices 1+2 (core framework + commit) ([4249374](https://codeberg.org/goern/forgejo-mcp/commit/4249374bfe50b9153692c4be66bd4771ceeb4190)), closes [#148](https://codeberg.org/goern/forgejo-mcp/issues/148)
* ✨ MCP resource templates — slices 4+5 (repo+owner, issue+comment) ([79d0940](https://codeberg.org/goern/forgejo-mcp/commit/79d0940a9bd69ac5465f3906d40a70fcba76be8a))
* ✨ MCP resource templates — slices 6+7 (PR resource + docs/wrap) ([f6cc2f1](https://codeberg.org/goern/forgejo-mcp/commit/f6cc2f1c40203b384bb95e5ad3400c85ed7f428a))

### :bug: Fixes

* ✏️ rename CommmentsTruncated → CommentsTruncated in pull resource ([683404c](https://codeberg.org/goern/forgejo-mcp/commit/683404c351070aab4a1ce4235d2c704a8af5959f))
* 🐛 map parse errors via MapForgejoError in commit resource ([81d1945](https://codeberg.org/goern/forgejo-mcp/commit/81d194573c542a5085359a1c182cbf7992287e93))
* 🐛 map parse errors via MapForgejoError in owner resource ([6cecf67](https://codeberg.org/goern/forgejo-mcp/commit/6cecf677200e482ad16cd64470d41603ed69c7f5))
* 🐛 map parse errors via MapForgejoError in repo resource ([0c177af](https://codeberg.org/goern/forgejo-mcp/commit/0c177af796dcada159d6202e0dc5b934acbbb8b5))
* 🐛 map parse errors via MapForgejoError in status resource ([10c8403](https://codeberg.org/goern/forgejo-mcp/commit/10c84032c08ac9a0f5b4f144963ae1529159b732))
* 🐛 openspec spec/release-tools-image add Purpose + Requirements headers ([cefe9ef](https://codeberg.org/goern/forgejo-mcp/commit/cefe9ef026cfcc44a59caaca80936830dc53ec02))
* 🐛 owner resource: surface orgErr on transport failure, explicit -32003 on both-404 ([19f1efd](https://codeberg.org/goern/forgejo-mcp/commit/19f1efd000e83eedea0506f1ef0ffabc4b7b17c7))
* 🐛 reject empty/whitespace URI segments in forgejo:// parser ([55a39f4](https://codeberg.org/goern/forgejo-mcp/commit/55a39f4bfbc3fea5a3328bc80eb7c0f7cc4afbb5))
* 🐛 request EmbeddedListCap+1 issue comments to detect truncation ([321b1a0](https://codeberg.org/goern/forgejo-mcp/commit/321b1a08496a9c3a59c3f573c22aeca69a37f6fb))
* 🐛 request EmbeddedListCap+1 PR comments to detect truncation ([9e5b930](https://codeberg.org/goern/forgejo-mcp/commit/9e5b930ad41f0984de22a453522032365f743d81))
* 🐛 request EmbeddedListCap+1 PR reviews to detect truncation ([182898a](https://codeberg.org/goern/forgejo-mcp/commit/182898a2e33b93d3fceff63f0159c127ff377793)), closes [#172](https://codeberg.org/goern/forgejo-mcp/issues/172)
* 🐛 request EmbeddedListCap+1 statuses to detect truncation ([ee1217d](https://codeberg.org/goern/forgejo-mcp/commit/ee1217d830fa9e44617559307994777c0e03348d))
* 🐛 unwrap ResourceError in commit resource handler ([f8d661e](https://codeberg.org/goern/forgejo-mcp/commit/f8d661eb3547b6864fa661b43598c723779ea6ae))
* 💚 PaC task annotation YAML folding — collapse to single-line bracketed list ([3a12931](https://codeberg.org/goern/forgejo-mcp/commit/3a12931fb7d9961b0593a372b2b0fe87f9ee097b)), closes [#172](https://codeberg.org/goern/forgejo-mcp/issues/172)
* 💚 use GO_IMAGE for license-check to break bootstrap circular dep ([1939dbf](https://codeberg.org/goern/forgejo-mcp/commit/1939dbfabbe69c0d7b43787af8973f2a2f15bc34))
* 🔥 remove Forgejo CI workflows superseded by Tekton pipeline ([1777cca](https://codeberg.org/goern/forgejo-mcp/commit/1777cca428f164750337b8fb3eef83f92ff517da))
* 🚨 gofmt drift on resource files ([8409fdc](https://codeberg.org/goern/forgejo-mcp/commit/8409fdc6dbc6d29e7a971e785a896140bf04086d))

### :memo: Documentation

* 📚 demos walkthrough for forgejo:// resource templates ([945b54b](https://codeberg.org/goern/forgejo-mcp/commit/945b54b61cdb57d035c4d4c0593b21b7bcaf2c8e))
* 📝 ADR addendum — Tekton hard cutover after v2.25.1 ([4eed83a](https://codeberg.org/goern/forgejo-mcp/commit/4eed83aa5292ad4045933f4ecd45db3dd13e7e6a)), closes [#164](https://codeberg.org/goern/forgejo-mcp/issues/164)
* 📝 openspec proposal for MCP resource templates ([c8c2c0a](https://codeberg.org/goern/forgejo-mcp/commit/c8c2c0afd55ef0a38c67972b095f51240a8470af))

### :zap: Refactor

* 🏗️ classify parse errors via sentinel ErrInvalidParams (-32602) ([1aa797a](https://codeberg.org/goern/forgejo-mcp/commit/1aa797ab7aa014e86ef0f7db13e63ab27b83b787))

### :repeat: CI

* ✨ add go-licenses check + Conventional Commits PR title gate ([508c7c0](https://codeberg.org/goern/forgejo-mcp/commit/508c7c0c68f2fd6941c017eafe07ec33cbf96dee))

### :repeat: Chore

* 🗂️ bd: close fix-pull_172 (ylb + 13 children — PR [#172](https://codeberg.org/goern/forgejo-mcp/issues/172) review fixes shipped) ([52f41f5](https://codeberg.org/goern/forgejo-mcp/commit/52f41f586d4340333ba54b62430cd1234a85b8c3))
* 🗂️ bd: close forgejo-mcp-13x (PR [#172](https://codeberg.org/goern/forgejo-mcp/issues/172) merged) ([90d064b](https://codeberg.org/goern/forgejo-mcp/commit/90d064bf2c732ecf584e3b70b1bf9f0e3da778d8))
* 🗂️ bd: close forgejo-mcp-pkz (PR [#173](https://codeberg.org/goern/forgejo-mcp/issues/173) merged) ([2dbb148](https://codeberg.org/goern/forgejo-mcp/commit/2dbb1487715e113a8be08d82cb978c0f3ad74ca8))
* 🗂️ bd: log forgejo-mcp-1tc (openspec spec/release-tools-image fix on PR [#148](https://codeberg.org/goern/forgejo-mcp/issues/148)) ([2b10704](https://codeberg.org/goern/forgejo-mcp/commit/2b10704d7296f11ad9f83affb0d504ab62c2f421))
* 🗂️ bd: log forgejo-mcp-pkz (resource templates demo) ([3587e04](https://codeberg.org/goern/forgejo-mcp/commit/3587e04318bbd0a841ab7930c141090903b09ea4)), closes [#173](https://codeberg.org/goern/forgejo-mcp/issues/173)
* 🗂️ bd: log forgejo-mcp-wbw (PaC task annotation YAML folding fix on PR [#172](https://codeberg.org/goern/forgejo-mcp/issues/172)) ([67a7532](https://codeberg.org/goern/forgejo-mcp/commit/67a7532510901a253fa317ec6a1d52cc7f72aca6))
* 🗂️ bd: log mcp-resources-impl team (13x in_progress, 7ra/7de follow-ups) ([4112c7a](https://codeberg.org/goern/forgejo-mcp/commit/4112c7aab0155ceb1130c4154ad5c3bc32797808)), closes [#172](https://codeberg.org/goern/forgejo-mcp/issues/172)
* 🗂️ bd: log PR [#172](https://codeberg.org/goern/forgejo-mcp/issues/172) review-finding fix beads (parent ylb + 13 children) ([c1c95cb](https://codeberg.org/goern/forgejo-mcp/commit/c1c95cbe2b88a265612023ffb37c7aac09709241))
* 🗂️ close forgejo-mcp-46j + forgejo-mcp-1p1 session wrap ([2de0fc7](https://codeberg.org/goern/forgejo-mcp/commit/2de0fc7cf540a3351040296e6424ad4b30bd6e63))
* 🗂️ close forgejo-mcp-het — focus-mode dep graph shipped ([c7c9167](https://codeberg.org/goern/forgejo-mcp/commit/c7c9167761865d79d398b8e83654895a70cd003b))
* 🗂️ close forgejo-mcp-j52, e9i, td8 — v2.25.1 session wrap ([43a421d](https://codeberg.org/goern/forgejo-mcp/commit/43a421dc90548c32fdef4c08c3c3e9bf7d6a4c96))
* 🗂️ move dashboard into .beads/ — ships next to its data ([042dee8](https://codeberg.org/goern/forgejo-mcp/commit/042dee8d6bab361e175887d8c1874e3bf376168f))
* AGENTS cleanup ([c644963](https://codeberg.org/goern/forgejo-mcp/commit/c6449633502cf244ecf4e97ab8b867fb6926beca))
* **deps:** update registry.access.redhat.com/hi/core-runtime:2.42 docker digest to c85f5e0 ([dab2e88](https://codeberg.org/goern/forgejo-mcp/commit/dab2e88937fccbc265f4ee1d74603354db921ec9))
* **deps:** update registry.access.redhat.com/hi/go:1.26.3-builder docker digest to 6bc8aae ([f9ad163](https://codeberg.org/goern/forgejo-mcp/commit/f9ad163769955bb92eba57a99e74074e6ca523bf))
* **deps:** update registry.access.redhat.com/hi/go:1.26.3-builder docker digest to 6f8cd67 ([82762f3](https://codeberg.org/goern/forgejo-mcp/commit/82762f3fdf1d7047e55ee229a97e69110a338ea3))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 6bc8aae ([bb93eff](https://codeberg.org/goern/forgejo-mcp/commit/bb93effcdf567e3fb0dc3723d2b8d451e4f26098))
* **deps:** update registry.access.redhat.com/hi/go:latest-builder docker digest to 6f8cd67 ([0d492cd](https://codeberg.org/goern/forgejo-mcp/commit/0d492cdc8fd11c7b632782e8cb7deaf7c01295f8))

## [Unreleased]

### Added

- Six wiki tools for page CRUD, bounded reads and revision history, plus the
  `forgejo://repo/{owner}/{repo}/wiki/{pageName}` resource template.
- MCP resource templates: 7 URI-addressable read surfaces (`forgejo://owner`, `forgejo://repo`, `forgejo://repo/.../commit`, `.../commit/.../status`, `.../issue`, `.../{kind}/.../comment`, `.../pr`). Coexists with the existing tool surface — no tool removed. Embedded lists capped at 30 items with truncation sentinel.

## [2.25.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.25.0...v2.25.1) (2026-05-26)

### :bug: Fixes

* 🐛 replace deprecated --output-signature with --bundle in cosign ([cee6465](https://codeberg.org/goern/forgejo-mcp/commit/cee64655e992fd17e77db81359b23777b6da76c5))
* 🔒️ repoint cosign-sign-release task at cosign-signing-key-artifacts ([7633666](https://codeberg.org/goern/forgejo-mcp/commit/763366673a31300ea0338178a3505b9e88edc637))
* 🔒️ repoint release-tools tekton tasks at cosign-signing-key-images ([d382534](https://codeberg.org/goern/forgejo-mcp/commit/d382534b5cf970a37732397e763e6aa0c58a066d))

### :repeat: Chore

* 🔧 default beads-dashboard status filter to open ([1003590](https://codeberg.org/goern/forgejo-mcp/commit/1003590e84fe7ee2eb92e8724552e5ab07eceee6))
* 🗂️ close forgejo-mcp-j52 after PR [#164](https://codeberg.org/goern/forgejo-mcp/issues/164) merged ([6a90151](https://codeberg.org/goern/forgejo-mcp/commit/6a90151541f28203bdb547204fa12ffccd7f889d))

## [2.25.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.24.2...v2.25.0) (2026-05-26)

### :sparkles: Features

* ✨ add CRT phosphor beads dashboard ([a620b17](https://codeberg.org/goern/forgejo-mcp/commit/a620b174c56fcfffe436ff7cb183e96e33837cda))
* ✨ add govulncheck + openspec to release-tools image ([c1316d8](https://codeberg.org/goern/forgejo-mcp/commit/c1316d8a7e60720337287e11ab77ec434e9586d1))
* ✨ render dep graph as subway map ([e6a6185](https://codeberg.org/goern/forgejo-mcp/commit/e6a61859559fdbc174975fa40f142b2bfabd119c))
* **ci:** 🚀 add release-tools image build + publish Tekton pipelines (iteration 2) ([5df98ba](https://codeberg.org/goern/forgejo-mcp/commit/5df98baca9a65f3b1dde12a816d760e9a71dcd87))
* **image:** 🐳 add release-tools OCI image source tree (iteration 1) ([240a544](https://codeberg.org/goern/forgejo-mcp/commit/240a544ed39b6889e3811d17bb4dea74d0224364))
* release-tools image source tree + build/publish Tekton pipelines ([#157](https://codeberg.org/goern/forgejo-mcp/issues/157)) ([e02cf56](https://codeberg.org/goern/forgejo-mcp/commit/e02cf5668f4f839645cf8f2b609210d08de71152))

### :bug: Fixes

* ✏️ buildah needs runAsUser 0 for chroot isolation with hi/go base ([41cdafc](https://codeberg.org/goern/forgejo-mcp/commit/41cdafc0bf060fe2cbb8be67041496c54abb62ff))
* ✏️ correct CEL macro files.any.exists → files.exists ([7706d17](https://codeberg.org/goern/forgejo-mcp/commit/7706d17411307a9a59a6c098370429b0ab69a363))
* 🐛 cosign sha256sum path — download to /tmp/cosign-linux-amd64 before verify ([8ffcd31](https://codeberg.org/goern/forgejo-mcp/commit/8ffcd31f83d89095eed980464e4ee94e4c4bda39))
* 🐛 filename mismatch in sha256sum + privileged SCC for buildah ([97ee636](https://codeberg.org/goern/forgejo-mcp/commit/97ee636e49f605e8d6338c8e9805e2eeaac024a6))
* 🐛 move release-tools PipelineRuns to .tekton/ root ([4649f98](https://codeberg.org/goern/forgejo-mcp/commit/4649f98c1bde32ad64c2887909b2418612faf031))
* 🐛 pipeline task fixes validated by run11 success ([0901bf0](https://codeberg.org/goern/forgejo-mcp/commit/0901bf0b9263462b3fee5d6a42d98db6987a7b95))
* 🐛 rootless buildah in build-image task for OpenShift SCC ([6a55f3f](https://codeberg.org/goern/forgejo-mcp/commit/6a55f3f02f1c584bb2b4c445f3356ebb5aceb9a8))
* 🔒️ address automated code review findings from PR [#157](https://codeberg.org/goern/forgejo-mcp/issues/157) ([d59b910](https://codeberg.org/goern/forgejo-mcp/commit/d59b9105e97405b7b0cd6116e42b4a8b7ae4f9ea))
* 🔒️ restore fail-closed cosign signing, remove bootstrap SKIP_SIGN ([8a282ca](https://codeberg.org/goern/forgejo-mcp/commit/8a282ca1e4ce59cb35c50f8b8573789457a5b914))
* 🔒️ SHA256-verify goreleaser+syft, drop piped install.sh ([da3cfb1](https://codeberg.org/goern/forgejo-mcp/commit/da3cfb12625190e908fc58480df47b6bde83063b))
* **ci:** 🔧 registry → codeberg.org/operate-first + cosign task bugs + bootstrap ([2f5dc51](https://codeberg.org/goern/forgejo-mcp/commit/2f5dc5123f3e378f695bc6acd3c26825566fec29))

### :memo: Documentation

* **openspec:** 📋 apply adversarial review patches to release-tools-image change ([ddbb5a0](https://codeberg.org/goern/forgejo-mcp/commit/ddbb5a091e527ba95555cd36cfa7bd9df819b4b8))
* **openspec:** 📋 propose release-tools-image change for op1st Tekton pipeline ([c814127](https://codeberg.org/goern/forgejo-mcp/commit/c81412792ef762cb9fa7de55784742a3c00a2ddc))

### :barber: Code-style

* 💄 calm CRT text styling for legibility ([3dec0b9](https://codeberg.org/goern/forgejo-mcp/commit/3dec0b9478e3911fddfb807c520f73395fa61eab)), closes [#e8f0e8](https://codeberg.org/goern/forgejo-mcp/issues/e8f0e8) [#0a0c0a](https://codeberg.org/goern/forgejo-mcp/issues/0a0c0a)
* 💄 drop oversized #BEADS hero from dashboard ([840f996](https://codeberg.org/goern/forgejo-mcp/commit/840f996de58c11feb95fef399f29043019d4eb11)), closes [#BEADS](https://codeberg.org/goern/forgejo-mcp/issues/BEADS)

### :zap: Refactor

* ♻️ rewrite .tekton/tasks/ to use release-tools image ([0dcb2e1](https://codeberg.org/goern/forgejo-mcp/commit/0dcb2e14e9f1986bb427f1b469d5b7a473ccea3d))

### :repeat: Chore

* 📋 archive release-tools-image openspec change + sync spec ([bd92d21](https://codeberg.org/goern/forgejo-mcp/commit/bd92d217e734e28557672705f9a772bc0a37d089))
* 🔧 set vendor label to 'Operate First, by #B4mad' ([0f1e649](https://codeberg.org/goern/forgejo-mcp/commit/0f1e6492ab5a732a433eca3b93d3b82b5a719a44))
* 🗂️ beads close forgejo-mcp-00o, 3h2, aps + session wrap ([1137f7e](https://codeberg.org/goern/forgejo-mcp/commit/1137f7eee788a60a44941765794130acb7b27bd4))
* 🗂️ beads jsonl claim forgejo-mcp-3h2 + forgejo-mcp-00o ([a7883a6](https://codeberg.org/goern/forgejo-mcp/commit/a7883a62eda9f163a7402cb4a30cf24bf0e14ead))
* 🗂️ beads jsonl close forgejo-mcp-p1p ([bbe36d6](https://codeberg.org/goern/forgejo-mcp/commit/bbe36d6b4eabf724013acb74112113f2f751eaaa))
* 🗂️ beads jsonl post-[#155](https://codeberg.org/goern/forgejo-mcp/issues/155) merge ([9c84d7f](https://codeberg.org/goern/forgejo-mcp/commit/9c84d7f2274fd202bc4bce931fddd96ecb392177))
* 🗂️ beads jsonl post-PR[#157](https://codeberg.org/goern/forgejo-mcp/issues/157) merge + close forgejo-mcp-1b4 ([ef5cf05](https://codeberg.org/goern/forgejo-mcp/commit/ef5cf057f3a2c4479598b7d2a876238e68a14dad))
* 🗂️ beads jsonl post-PR[#157](https://codeberg.org/goern/forgejo-mcp/issues/157) review fixes ([ef300ba](https://codeberg.org/goern/forgejo-mcp/commit/ef300baed3878aa651c4547ce0266f8170784dd0))
* 🗂️ beads jsonl post-tasks rewrite ([1ecb952](https://codeberg.org/goern/forgejo-mcp/commit/1ecb9527c1f0953ff7a8a06086436b01501fcb63))
* 🗂️ beads jsonl: capture release pipeline findings on P0 image bead ([082c71e](https://codeberg.org/goern/forgejo-mcp/commit/082c71e7c8806794e6fa9802791965e845ce5935))
* 🗂️ merge beads jsonl after [#161](https://codeberg.org/goern/forgejo-mcp/issues/161) ([8c1df9d](https://codeberg.org/goern/forgejo-mcp/commit/8c1df9dd8ed658bd7b0b51a7cf310f675f513782))

## [2.24.2](https://codeberg.org/goern/forgejo-mcp/compare/v2.24.1...v2.24.2) (2026-05-25)

### :bug: Fixes

* **ci:** 🐛 move Go cache out of workspace to avoid goreleaser dirty-tree check ([efcec22](https://codeberg.org/goern/forgejo-mcp/commit/efcec225df0b2122422faee2466b6cbc838e8767))

### :repeat: Chore

* 🗂️ beads jsonl post-[#154](https://codeberg.org/goern/forgejo-mcp/issues/154) merge ([9254e60](https://codeberg.org/goern/forgejo-mcp/commit/9254e60e6a7d974cc2f9b1bddafae24c6fceea37))

## [2.24.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.24.0...v2.24.1) (2026-05-25)

### :bug: Fixes

* **ci:** 🐛 collapse goreleaser Task install+run into single step ([94b2c89](https://codeberg.org/goern/forgejo-mcp/commit/94b2c89a040499316dc1947fd7ca12538f7cffa3))

### :repeat: Chore

* 🗂️ beads jsonl post-[#153](https://codeberg.org/goern/forgejo-mcp/issues/153) merge ([1858753](https://codeberg.org/goern/forgejo-mcp/commit/1858753435480cf3726577f0ee5d8f8b9ca9d240))

## [2.24.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.23.1...v2.24.0) (2026-05-25)

### :sparkles: Features

* **ci:** 🚀 add Tekton release pipeline mirroring Forgejo Actions release ([cf3bddf](https://codeberg.org/goern/forgejo-mcp/commit/cf3bddf8c34f0f5be65e1464ebbda13c8a64927f))

### :bug: Fixes

* **ci:** 🔧 align release pipeline secret names with op1st-pipelines reality ([d2cc52b](https://codeberg.org/goern/forgejo-mcp/commit/d2cc52b433ab7f5c994e76045987ebf06e2f2e72))

### :memo: Documentation

* 📝 add Verifying Releases chapter with cosign instructions ([c1afa7a](https://codeberg.org/goern/forgejo-mcp/commit/c1afa7a3b2b45463aee87b3fd5c4ad9e6b762413))

### :repeat: Chore

* 🔥 remove stale secrets/ + point at op1st-emea-b4mad as normative cosign pub ([b63095f](https://codeberg.org/goern/forgejo-mcp/commit/b63095f21140eddef42f4a828b3cea0222d5e33e))
* 🗂️ beads jsonl post-[#150](https://codeberg.org/goern/forgejo-mcp/issues/150) merge ([641e8f1](https://codeberg.org/goern/forgejo-mcp/commit/641e8f1148ef72f5749ec11f2a8cba1d29e1d913))
* 🗂️ beads jsonl post-[#151](https://codeberg.org/goern/forgejo-mcp/issues/151) merge ([ca93489](https://codeberg.org/goern/forgejo-mcp/commit/ca93489319db0a220e576ae0e62f81a9045f7da5))
* 🗂️ beads jsonl post-[#152](https://codeberg.org/goern/forgejo-mcp/issues/152) merge ([ddc8206](https://codeberg.org/goern/forgejo-mcp/commit/ddc8206f5a4750a1f3da1b920f40ee3fe983e7b2))
* **ci:** 🔌 soft-disable Forgejo release workflow auto-trigger ([2cd6682](https://codeberg.org/goern/forgejo-mcp/commit/2cd6682ba7df3fbb3c285469230eb5964c28c5c6)), closes [#150](https://codeberg.org/goern/forgejo-mcp/issues/150)

## [2.23.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.23.0...v2.23.1) (2026-05-25)

### :bug: Fixes

* 🚨 release: inject main.Version + use 'version' subcommand in smoke-test ([c74da84](https://codeberg.org/goern/forgejo-mcp/commit/c74da842681bb9b2cd73de5fb79fea71399ee67a)), closes [#172](https://codeberg.org/goern/forgejo-mcp/issues/172)

### :memo: Documentation

* 📝 credit byteflavour for v2.23.0 stateless-auth + NixOS docs ([298c6e4](https://codeberg.org/goern/forgejo-mcp/commit/298c6e48d91e0d65fbea434cc83ab981832d6ddc)), closes [#138](https://codeberg.org/goern/forgejo-mcp/issues/138) [#146](https://codeberg.org/goern/forgejo-mcp/issues/146)

### :repeat: Chore

* update beads jsonl ([a2756d4](https://codeberg.org/goern/forgejo-mcp/commit/a2756d440513d4a063dd0799a1dc0f3906794ce3))

## [2.23.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.22.0...v2.23.0) (2026-05-25)

### :sparkles: Features

* ✨ add 14 MCP tools for Forgejo releases and release attachments ([a41115b](https://codeberg.org/goern/forgejo-mcp/commit/a41115b9bbe442b036d84053c68349abb6fc9fb0))
* robust stateless auth with security fixes and improved tests ([4969ee5](https://codeberg.org/goern/forgejo-mcp/commit/4969ee588180ea5bbce501ea2262b0573e6f12f8))
* stateless per-request token handling for HTTP/SSE transports ([684844c](https://codeberg.org/goern/forgejo-mcp/commit/684844cbe6839ea68dc1f474bee185bc68682537))

### :bug: Fixes

* 🔒️ bump golang.org/x/crypto to v0.52.0 (GO-2026-5018) ([98b3cd5](https://codeberg.org/goern/forgejo-mcp/commit/98b3cd572aafd3cc940f72b56b2bc2baa7206064))
* 🔒️ bump x/net to v0.55.0 + jsonparser to v1.1.2 (govulncheck) ([e084bf7](https://codeberg.org/goern/forgejo-mcp/commit/e084bf70f7c1386c1b35ad933f5e1d2a698ee366))

### :memo: Documentation

* 📝 add demos/README.md index grouping demos by topic cluster ([621e664](https://codeberg.org/goern/forgejo-mcp/commit/621e6648d02b67d22801b9973507b41e8dec4e2d))
* 📝 add multi-tenant HTTP mode documentation and demo ([b53143f](https://codeberg.org/goern/forgejo-mcp/commit/b53143f18c45c547b2080f90ce5a2d51513753f8))
* 📝 add Radicle mirror clone instructions to README ([097516a](https://codeberg.org/goern/forgejo-mcp/commit/097516ade85c3b04c388efcce8708d7be5523261))
* 📝 add showboat demos for v2.22.0 (org labels, bounded responses) ([4baeb30](https://codeberg.org/goern/forgejo-mcp/commit/4baeb3030eebf85cf2beaada37c2ba19432689fe))
* 📝 archive 5 delivered openspec changes, track 2 unimplemented ([7eb8a34](https://codeberg.org/goern/forgejo-mcp/commit/7eb8a342346c40f95a9ebd8551e0f52e39469561)), closes [#129](https://codeberg.org/goern/forgejo-mcp/issues/129)
* 📝 archive add-releases-support, sync release-management spec ([1dc7a17](https://codeberg.org/goern/forgejo-mcp/commit/1dc7a17fb28b7c5dc47280abdcf609e7e8854328)), closes [#134](https://codeberg.org/goern/forgejo-mcp/issues/134)
* 📝 battle-test forgejo-action-code-review, resolve C4 spike ([48809bd](https://codeberg.org/goern/forgejo-mcp/commit/48809bd3a5cdf3880f30f01955c6cc7c4362a41d))
* 📝 link demos/ index from top-level README ([e55c259](https://codeberg.org/goern/forgejo-mcp/commit/e55c259ae5612adc83cad4ee68b1563430c2d2af))
* 📝 retrofit openspec for stateless-http-auth ([#137](https://codeberg.org/goern/forgejo-mcp/issues/137), PR [#138](https://codeberg.org/goern/forgejo-mcp/issues/138)) ([df15877](https://codeberg.org/goern/forgejo-mcp/commit/df15877777b177d9d237af26fab3c4a829ba61de))
* improve NixOS installation instructions ([9e29a13](https://codeberg.org/goern/forgejo-mcp/commit/9e29a130369f24b9f715857fb073e15f711f8dd5))

### :barber: Code-style

* 🎨 apply gofmt -w to operation/* and pkg/* ([34effc8](https://codeberg.org/goern/forgejo-mcp/commit/34effc817fb5f85bb0bbafd6919f1b5511ba625a))

### :repeat: CI

* 🔒️ add cosign-keygen.sh producing SOPS-encrypted k8s Secret ([42614b0](https://codeberg.org/goern/forgejo-mcp/commit/42614b036b9cb7eaf58ca97f2f5e8b55bfdd14ab))
* 🔒️ provision cosign signing material for release pipeline ([d3fcc3d](https://codeberg.org/goern/forgejo-mcp/commit/d3fcc3d2eb45d4e119e82e51ffba37d724888556))
* 🔧 gitleaks: allow placeholder tokens in demo docs ([ed5f419](https://codeberg.org/goern/forgejo-mcp/commit/ed5f4191954d3945d31d7d11850f0ed9c0974730))
* 🚀 add Forgejo Actions CI workflow with Go cache ([815a2d0](https://codeberg.org/goern/forgejo-mcp/commit/815a2d042674a47847645e19ae8a604150ede8f3))
* 🚀 add gitleaks scanning (Tekton + pre-commit) ([b936f8a](https://codeberg.org/goern/forgejo-mcp/commit/b936f8ab207ef1a56129ba45ff6890caf4ba0676))
* 🚀 add vet, gofmt-check, mod-tidy, lint, race, govulncheck to go-ci ([738d979](https://codeberg.org/goern/forgejo-mcp/commit/738d9795533c29c2da0814c5e5ad5c3d07269bff))
* 🚀 drop redundant PaC annotations on openspec-validate ([2b5721a](https://codeberg.org/goern/forgejo-mcp/commit/2b5721aaa114d2954121f737e1684ab8001d1504))
* 🚀 enable checksums and per-archive CycloneDX SBOMs in goreleaser ([74f601a](https://codeberg.org/goern/forgejo-mcp/commit/74f601a4eb90e191c51c36c66117ecf00bd87cbb))
* 🚀 release.yml: syft + cosign install, smoke-test, conditional sign ([c82fbee](https://codeberg.org/goern/forgejo-mcp/commit/c82fbeef424f0a4ae11eddff56344e0758e76991))

### :repeat: Chore

* 🔧 add Claude Code agent team infrastructure for multi-agent workflows ([3a73026](https://codeberg.org/goern/forgejo-mcp/commit/3a73026b164e83aa0438edb54c85962348d9ea44))
* 🔧 bd: claim 51l, link PR [#144](https://codeberg.org/goern/forgejo-mcp/issues/144) ([23be9fd](https://codeberg.org/goern/forgejo-mcp/commit/23be9fdaa5e708133705ae07989cb27f3acfc2ab))
* 🔧 bd: claim forgejo-mcp-9n2, link PR [#143](https://codeberg.org/goern/forgejo-mcp/issues/143) ([eed502b](https://codeberg.org/goern/forgejo-mcp/commit/eed502bab4d0d76a53b28c5654860af3ecf0a420))
* 🔧 bd: claim+close 02o (PR [#145](https://codeberg.org/goern/forgejo-mcp/issues/145) labeled Kind/Security) ([45bdadc](https://codeberg.org/goern/forgejo-mcp/commit/45bdadc2e0645b92ad350bc2209cfd7d9958a310))
* 🔧 bd: close 51l (PR [#144](https://codeberg.org/goern/forgejo-mcp/issues/144) merged) ([c0416e3](https://codeberg.org/goern/forgejo-mcp/commit/c0416e376d6655e61b08dab869a976a0a922adca))
* 🔧 bd: close 9n2, file e9i (ci.yml run [#147](https://codeberg.org/goern/forgejo-mcp/issues/147) failure) ([2ff1ddd](https://codeberg.org/goern/forgejo-mcp/commit/2ff1ddd2de645cc414d85e5f861a942f55271f5a))
* 🔧 bd: close dhd (PR [#147](https://codeberg.org/goern/forgejo-mcp/issues/147) merged), claim 1l5 RFC ([ebb70b3](https://codeberg.org/goern/forgejo-mcp/commit/ebb70b3dbc1c14414856238cad7c0a46fc3e0122))
* 🔧 bd: file + close forgejo-mcp-5x8 (PaC webhook fix) ([f305e33](https://codeberg.org/goern/forgejo-mcp/commit/f305e33fc295f034c502da14f67f3b82d03e6671))
* 🔧 bd: file C5 spike + C4 cleanup issues, link to forgejo-mcp-673 ([b6eb0a9](https://codeberg.org/goern/forgejo-mcp/commit/b6eb0a99777afd3e59bd9a08f98db23dff539133))
* 🔧 bd: file CI hardening epic (Steps 1–3 + follow-ups) ([f4cacf1](https://codeberg.org/goern/forgejo-mcp/commit/f4cacf1bd19ca15235bd1ae55f104b54d2e6b8f3))
* 🔧 bd: file dhd (gitleaks placeholder allowlist), claim, link PR [#147](https://codeberg.org/goern/forgejo-mcp/issues/147) ([fa2c5fc](https://codeberg.org/goern/forgejo-mcp/commit/fa2c5fc79eafc3482f770a01835d9da3017a9407))
* 🔧 reconcile .gitignore ([7063249](https://codeberg.org/goern/forgejo-mcp/commit/7063249513ad3cf75fe7b15cee436f3aef47046e))
* 🔧 switch Containerfile to Project Hummingbird base images ([3d8ade1](https://codeberg.org/goern/forgejo-mcp/commit/3d8ade1dd68626c7f99aebbec1307aace950d9fe))
* **deps:** update registry.access.redhat.com/hi/go docker tag to v1.26.3 ([a623431](https://codeberg.org/goern/forgejo-mcp/commit/a623431f3cd29e9da12d4a482b4e5d5026bf4d24))
* update beads jsonl ([bbbf84e](https://codeberg.org/goern/forgejo-mcp/commit/bbbf84ec266538b91b8e2bd375aa8ec5d36b99f9))

## [2.22.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.21.0...v2.22.0) (2026-05-12)

### :sparkles: Features

* add list_org_labels + merge org labels in list_repo_labels ([#130](https://codeberg.org/goern/forgejo-mcp/issues/130)) ([8862e83](https://codeberg.org/goern/forgejo-mcp/commit/8862e839138d33b5e1d80648e52b31617e0babc8)), closes [#125](https://codeberg.org/goern/forgejo-mcp/issues/125)
* bounded responses for get_pull_request_diff + get_file_content ([#131](https://codeberg.org/goern/forgejo-mcp/issues/131)) ([4cebe0b](https://codeberg.org/goern/forgejo-mcp/commit/4cebe0b0fd9cb31b0a1d935786cc96d9ed63a29b)), closes [#124](https://codeberg.org/goern/forgejo-mcp/issues/124)

### :bug: Fixes

* 🐛 send assignees array in update_issue ([6291213](https://codeberg.org/goern/forgejo-mcp/commit/62912136638dd7b2c6f0a6581a25da300d04b6b4)), closes [goern/forgejo-mcp#128](https://codeberg.org/goern/forgejo-mcp/issues/128)

### :memo: Documentation

* 📝 add openspec change for releases support ([#127](https://codeberg.org/goern/forgejo-mcp/issues/127)) ([d0bab23](https://codeberg.org/goern/forgejo-mcp/commit/d0bab236ba5ae03b6cf238a5f9f1f6fa8cde1fc6))
* 📝 add Purpose+Requirements headers to cli-mode spec ([23db899](https://codeberg.org/goern/forgejo-mcp/commit/23db89942529935bec24e8ae290ab608cc468195))
* 📝 add Purpose+Requirements headers to PR specs ([c8a7883](https://codeberg.org/goern/forgejo-mcp/commit/c8a7883f9424d99a52435aa13af8144d6e14cabb))
* 📝 add spec deltas to forgejo-action-code-review change ([a83a033](https://codeberg.org/goern/forgejo-mcp/commit/a83a03361d98eb743323c7cbcd2beeba614cc7e5))
* 📝 codify output-bounding rule for MCP tools ([1412cbe](https://codeberg.org/goern/forgejo-mcp/commit/1412cbe15ff9b464fc61cda451c85f0e117c48d8)), closes [#124](https://codeberg.org/goern/forgejo-mcp/issues/124) [#124](https://codeberg.org/goern/forgejo-mcp/issues/124)
* **extension:** address review feedback on [#118](https://codeberg.org/goern/forgejo-mcp/issues/118) ([a88c2a3](https://codeberg.org/goern/forgejo-mcp/commit/a88c2a325c337a15eb5e1001db4b4983085850f5))

### :zap: Refactor

* ♻️ rename openspec Tekton PipelineRuns ([85a8f4f](https://codeberg.org/goern/forgejo-mcp/commit/85a8f4fee401f60d16224aea673109bcd498a356))

### :repeat: CI

* 🚀 add openspec validate workflow ([1f6b256](https://codeberg.org/goern/forgejo-mcp/commit/1f6b256cfcb42e01e04d15e47aed81b774e6e554))
* 🚀 migrate CI from Forgejo Actions to op1st Tekton ([ae35a30](https://codeberg.org/goern/forgejo-mcp/commit/ae35a303a8c872b91f19fa6c6a6451777358aa6b))
* 🚀 migrate openspec validate from Forgejo Actions to op1st Tekton ([fbd1203](https://codeberg.org/goern/forgejo-mcp/commit/fbd1203e63e86fc3a1fb8dd09e32a0bd0f064e7b))

### :repeat: Chore

* 🔧 close beads forgejo-mcp-43k (Tekton CI migration) ([0be622d](https://codeberg.org/goern/forgejo-mcp/commit/0be622df177d909ff24d684cc234436dca87428c))
* 🔧 close forgejo-mcp-efo in beads tracker ([616c1ce](https://codeberg.org/goern/forgejo-mcp/commit/616c1ce1b4b3dec95967794d83a05b98c140ee82))
* 🔧 close forgejo-mcp-fdx (openspec Tekton migration) ([a385896](https://codeberg.org/goern/forgejo-mcp/commit/a385896d19447ceeddc24f80d080dd9da2ab3c6a))
* 🔧 ignore __pycache__ and add codeberg-issue-triage skill ([64b6a54](https://codeberg.org/goern/forgejo-mcp/commit/64b6a5443bdaeac126da45ef9c3958657829bffb))
* 🔧 link forgejo-mcp-43k bead to Codeberg [#133](https://codeberg.org/goern/forgejo-mcp/issues/133) ([6adda88](https://codeberg.org/goern/forgejo-mcp/commit/6adda88201be1693e2475c93cd64c67a0da8fbb8))
* 🔧 note PR [#130](https://codeberg.org/goern/forgejo-mcp/issues/130) merge in forgejo-mcp-7ch bead ([c0a8b20](https://codeberg.org/goern/forgejo-mcp/commit/c0a8b20d5465891d97f7f3b6340cb52156d7951b))
* 🔧 retest PaC after PAT scope fix ([59da82c](https://codeberg.org/goern/forgejo-mcp/commit/59da82c70ae7b89a8323150103e1f6bb7b71aff3))
* 🔧 retrigger PaC after PAT scope expansion ([a27df63](https://codeberg.org/goern/forgejo-mcp/commit/a27df637dcb5605333ad7c90b37b94ab436e0311))
* 🔧 retrigger PaC after webhook install ([2f496b4](https://codeberg.org/goern/forgejo-mcp/commit/2f496b499e3f1865e2e38cb6f8d48999c74cbbfb))
* 🔧 retrigger to confirm openspec PaC status flake is transient ([0e36348](https://codeberg.org/goern/forgejo-mcp/commit/0e36348640e9e0ba1a6ef312478c14d03581527e))
* 🔧 slim opsx to core 4 commands (apply/archive/explore/propose) ([7e718f5](https://codeberg.org/goern/forgejo-mcp/commit/7e718f509407d82e75326a25e034d52f538b46b5))
* 🔧 track add-bounded-text-responses follow-up in beads ([602ecaa](https://codeberg.org/goern/forgejo-mcp/commit/602ecaa070d131df8f07fbb054bd3c353ed91441)), closes [#124](https://codeberg.org/goern/forgejo-mcp/issues/124)
* 🔧 track follow-up bd issues from [#127](https://codeberg.org/goern/forgejo-mcp/issues/127) release-spec work ([0e53c51](https://codeberg.org/goern/forgejo-mcp/commit/0e53c511c64f8f6e48bc878d6a9f7ab02c7ea848)), closes [#129](https://codeberg.org/goern/forgejo-mcp/issues/129)

## [2.21.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.20.0...v2.21.0) (2026-05-07)

### :sparkles: Features

* **extension:** package as Claude Desktop Extension (.mcpb) ([998f92b](https://codeberg.org/goern/forgejo-mcp/commit/998f92b214ab8efb1a2bb7a1206b35aa4f3ca7e6))

### :memo: Documentation

* 📝 credit synath for .mcpb packaging and add claude-code agent ([8332e92](https://codeberg.org/goern/forgejo-mcp/commit/8332e92df862c27c3f111da13843e52c6bb3f5a6)), closes [#118](https://codeberg.org/goern/forgejo-mcp/issues/118) [116/#117](https://codeberg.org/116/forgejo-mcp/issues/117)

### :repeat: CI

* 🚀 build and attach .mcpb extension on tagged release ([fdc6305](https://codeberg.org/goern/forgejo-mcp/commit/fdc630558723bb53294af11b752f6e3ea5c6d0e4))

### :repeat: Chore

* 🔧 add mcpb and help make targets ([679d593](https://codeberg.org/goern/forgejo-mcp/commit/679d5939347dce4f9063a82acc1caee6fa310dca))
* **deps:** update golang:1.26-alpine docker digest to 91eda97 ([cb058c3](https://codeberg.org/goern/forgejo-mcp/commit/cb058c3c8faf8a2a52c6060903c198776f4a1624))
* **deps:** update golang:1.26-alpine docker digest to e58f92c ([13e52b5](https://codeberg.org/goern/forgejo-mcp/commit/13e52b56f30f8fb2e85467b5ee0e4b3c8630a8d2))

## [2.20.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.19.0...v2.20.0) (2026-05-06)

### :sparkles: Features

* add list_repo_contents and get_repo_tree MCP tools ([8c0759d](https://codeberg.org/goern/forgejo-mcp/commit/8c0759de5b1aed5ce0482374dcb9fb80ba7d4720))
* get_file_content returns plain text by default ([d76be68](https://codeberg.org/goern/forgejo-mcp/commit/d76be6886671e4f086d3c2965087ddc3a0c34b12))
* name binary-file case in get_file_content description ([c2c33de](https://codeberg.org/goern/forgejo-mcp/commit/c2c33de1846354e078d7478872d6d05bb1076ef4)), closes [#116](https://codeberg.org/goern/forgejo-mcp/issues/116)

### :memo: Documentation

* 📝 add BrilliantKahn to contributors with first-OSS-PR note ([7f214f5](https://codeberg.org/goern/forgejo-mcp/commit/7f214f503230651f0b95d126c6c6f8ab6942f742))

## [2.19.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.18.0...v2.19.0) (2026-05-02)

### :sparkles: Features

* add issue & comment attachment tools ([#109](https://codeberg.org/goern/forgejo-mcp/issues/109)) ([d0cfd66](https://codeberg.org/goern/forgejo-mcp/commit/d0cfd6691dedf6e1cf4ab37290630043b9c07655))

### :bug: Fixes

* check merged bool in MergePullRequestFn ([#113](https://codeberg.org/goern/forgejo-mcp/issues/113)) ([5326fb4](https://codeberg.org/goern/forgejo-mcp/commit/5326fb41928d0481289108ee2994b5ef1f9e237c))
* use ServerVersion for connection check instead of GetMyUserInfo ([#112](https://codeberg.org/goern/forgejo-mcp/issues/112)) ([b427041](https://codeberg.org/goern/forgejo-mcp/commit/b42704109733a5a812da8635d16ca41f09893cd7))

### :memo: Documentation

* 📝 add synath and heathen711 to contributors ([db0d925](https://codeberg.org/goern/forgejo-mcp/commit/db0d925f5f95dac48cde5724b742452ae5b47a8f)), closes [#112](https://codeberg.org/goern/forgejo-mcp/issues/112) [#113](https://codeberg.org/goern/forgejo-mcp/issues/113) [#106](https://codeberg.org/goern/forgejo-mcp/issues/106)
* 📝 amend issue-attachments spec: 1 MiB cap, always include download URL ([91bc2dd](https://codeberg.org/goern/forgejo-mcp/commit/91bc2dd30afad1455cb7122d206def990c6e43e2)), closes [#2](https://codeberg.org/goern/forgejo-mcp/issues/2)

## [2.18.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.17.0...v2.18.0) (2026-04-21)

### :sparkles: Features

* ✨ add issue/PR time tracking and stopwatch tools ([e28cd91](https://codeberg.org/goern/forgejo-mcp/commit/e28cd91262b06a19193b0bc56eae8b83e7d2227d))

### :memo: Documentation

* 📝 add issue-attachment spec and beads issue tracking ([ae2c981](https://codeberg.org/goern/forgejo-mcp/commit/ae2c9813add8644b48e6cb108256799a9f2466c7)), closes [#106](https://codeberg.org/goern/forgejo-mcp/issues/106) [#98](https://codeberg.org/goern/forgejo-mcp/issues/98)
* 📝 add issue/PR time tracking spec ([3d9fd1a](https://codeberg.org/goern/forgejo-mcp/commit/3d9fd1af5008e9ed8162019e0940bacb90c70c96))

### :repeat: Chore

* **deps:** update golang:1.26-alpine docker digest to 1fb7391 ([f5c89b5](https://codeberg.org/goern/forgejo-mcp/commit/f5c89b529fbb22c94b93c422c18ec608da2ac78e))
* **deps:** update golang:1.26-alpine docker digest to 27f8293 ([a24ccc7](https://codeberg.org/goern/forgejo-mcp/commit/a24ccc7b6d0e6902b2afb238be7d2dbd0b6678f0))
* **deps:** update golang:1.26-alpine docker digest to c2a1f7b ([de73b9e](https://codeberg.org/goern/forgejo-mcp/commit/de73b9e2b28e2af2a6f7e2e4d98baca4917ece71))
* **deps:** update golang:1.26-alpine docker digest to f853308 ([9c6540c](https://codeberg.org/goern/forgejo-mcp/commit/9c6540c207ce4fb9c0d70f9b698bf22fe273dcae))

## [2.17.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.16.0...v2.17.0) (2026-03-27)

### :sparkles: Features

* ✨ add streamable HTTP transport support ([#99](https://codeberg.org/goern/forgejo-mcp/issues/99)) ([cee3993](https://codeberg.org/goern/forgejo-mcp/commit/cee39936c04e80baf59143296e4643f27b4b16d1))

### :memo: Documentation

* 📝 update contributors with Vokuar and janbaer ([885e9c0](https://codeberg.org/goern/forgejo-mcp/commit/885e9c0f7c351547b5e2cbef702b6b9354e88189))

## [2.16.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.15.1...v2.16.0) (2026-03-20)

### :sparkles: Features

* ✨ add organization management tools (CRUD, membership, teams) ([2c4c02c](https://codeberg.org/goern/forgejo-mcp/commit/2c4c02c332101197a8aee1603162db8841d95e0f))
* add remove_issue_labels tool ([be758d4](https://codeberg.org/goern/forgejo-mcp/commit/be758d43739eae4d8a20e66c0389de7d932fbf36)), closes [ardi/ardi-crm#96](https://codeberg.org/ardi/ardi-crm/issues/96)

### :memo: Documentation

* ✨ add OpenSpec artifacts for organization management feature ([2d540a5](https://codeberg.org/goern/forgejo-mcp/commit/2d540a5b60d5e815bd6b0b823ed545790aeccd77)), closes [#92](https://codeberg.org/goern/forgejo-mcp/issues/92)
* 📝 add showboat demo for issue label management tools ([004a2c6](https://codeberg.org/goern/forgejo-mcp/commit/004a2c611f21938afa5b96558599554ed6558a22))
* 📝 add showboat demo for organization management tools ([cf407fd](https://codeberg.org/goern/forgejo-mcp/commit/cf407fdf27f5b0618077732c9a173d88fec8d83c))
* 📝 update contributors with ignasgil and dmikushin ([8e93b89](https://codeberg.org/goern/forgejo-mcp/commit/8e93b89274870843451f908d5066ee1def58a988))

### :repeat: Chore

* 🔥 remove obsolete smithery.yaml and mcp-settings-sample.json ([b040259](https://codeberg.org/goern/forgejo-mcp/commit/b040259f8f7eabeeba2b048ab1e022ef5c0fd949))

## [2.15.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.15.0...v2.15.1) (2026-03-14)

### :memo: Documentation

* ✨ add missing contributors (Ronmi Ren, jiriks74, th, opencode) ([6fbb827](https://codeberg.org/goern/forgejo-mcp/commit/6fbb827663ebb467ea1341e7ffe10960e627e75f)), closes [#51](https://codeberg.org/goern/forgejo-mcp/issues/51)

### :repeat: Chore

* bump github.com/mark3labs/mcp-go from v0.43.2 to v0.44.0 ([4a18f7f](https://codeberg.org/goern/forgejo-mcp/commit/4a18f7f8bd8325565453711a6480d7b9f3629976))

## [2.15.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.14.0...v2.15.0) (2026-03-11)

### :sparkles: Features

* add unified-notifications skill for GitHub and Codeberg ([39f3021](https://codeberg.org/goern/forgejo-mcp/commit/39f302107677a650ad6ec436f856759fe3c93c2b))
* add user agent configuration support ([d3cb629](https://codeberg.org/goern/forgejo-mcp/commit/d3cb629db7a6fde31cc97a14e54703daa838adb4))
* trigger 2.15.0 release ([9768a1d](https://codeberg.org/goern/forgejo-mcp/commit/9768a1d54ca5c22b44929a98deaecbcaa6642526))

### :memo: Documentation

* extend Contributors section with community contributors (intercom-fep.2.1) ([df8e7b9](https://codeberg.org/goern/forgejo-mcp/commit/df8e7b9698968ae15b65a393bb20e8ca448f8613))
* update contributors with new members, fix links, and add highlights ([d4c9ebb](https://codeberg.org/goern/forgejo-mcp/commit/d4c9ebb5032b284557ecc303cad93c03eb1e9ee5))

### :repeat: Chore

* **release:** 2.14.0 ([26e20b3](https://codeberg.org/goern/forgejo-mcp/commit/26e20b3626c29b4fdd897de760300073fb373e3a))

## [2.14.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.13.0...v2.14.0) (2026-03-11)

### :sparkles: Features

* add unified-notifications skill for GitHub and Codeberg ([39f3021](https://codeberg.org/goern/forgejo-mcp/commit/39f302107677a650ad6ec436f856759fe3c93c2b))
* add user agent configuration support ([d3cb629](https://codeberg.org/goern/forgejo-mcp/commit/d3cb629db7a6fde31cc97a14e54703daa838adb4))
* **notifications:** implement complete notification API ([78916f6](https://codeberg.org/goern/forgejo-mcp/commit/78916f6ef1f897b2597f45a91263fc5bf59f069a))
* trigger 2.15.0 release ([9768a1d](https://codeberg.org/goern/forgejo-mcp/commit/9768a1d54ca5c22b44929a98deaecbcaa6642526))

### :bug: Fixes

* **notifications:** address PR [#86](https://codeberg.org/goern/forgejo-mcp/issues/86) review comments ([2e5d62b](https://codeberg.org/goern/forgejo-mcp/commit/2e5d62bdbc63f69fa5cb294ada554d1f7179ce4d))

### :memo: Documentation

* add Contributors section to README (intercom-fep.1) ([17304d5](https://codeberg.org/goern/forgejo-mcp/commit/17304d5e766ba8adfee9edd668ea6f30e1efcb24))
* extend Contributors section with community contributors (intercom-fep.2.1) ([df8e7b9](https://codeberg.org/goern/forgejo-mcp/commit/df8e7b9698968ae15b65a393bb20e8ca448f8613))
* update contributors with new members, fix links, and add highlights ([d4c9ebb](https://codeberg.org/goern/forgejo-mcp/commit/d4c9ebb5032b284557ecc303cad93c03eb1e9ee5))

### :repeat: Chore

* **release:** 2.14.0 ([8d59fdf](https://codeberg.org/goern/forgejo-mcp/commit/8d59fdf0be545b88a3330878576e6ba2888c7e26))

## [2.14.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.13.0...v2.14.0) (2026-03-08)

### :sparkles: Features

* **notifications:** implement complete notification API ([78916f6](https://codeberg.org/goern/forgejo-mcp/commit/78916f6ef1f897b2597f45a91263fc5bf59f069a))

### :bug: Fixes

* **notifications:** address PR [#86](https://codeberg.org/goern/forgejo-mcp/issues/86) review comments ([2e5d62b](https://codeberg.org/goern/forgejo-mcp/commit/2e5d62bdbc63f69fa5cb294ada554d1f7179ce4d))

### :memo: Documentation

* add Contributors section to README (intercom-fep.1) ([6819590](https://codeberg.org/goern/forgejo-mcp/commit/681959021ba4f8b979a3ae206a7d7bfa3c9569ee))

## [2.13.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.12.0...v2.13.0) (2026-03-07)

### :sparkles: Features

* add check_notifications tool ([f075a45](https://codeberg.org/goern/forgejo-mcp/commit/f075a45467668cb634002b8e47c22d66fde731b2))
* add list_repo_milestones + list_repo_labels MCP tools (closes [#80](https://codeberg.org/goern/forgejo-mcp/issues/80)) ([8a87af1](https://codeberg.org/goern/forgejo-mcp/commit/8a87af15b90d91038f63a1e5eb03d021788959b9))

### :repeat: Chore

* **deps:** update golang:1.26-alpine docker digest to 2389ebf ([ebe684e](https://codeberg.org/goern/forgejo-mcp/commit/ebe684ebcc03859bfeac932a22cde644e4a0523d))

## [Unreleased]

### :sparkles: Features

* ✨ add `list_repo_milestones` and `list_repo_labels` MCP tools for milestone/label discovery ([#80](https://codeberg.org/goern/forgejo-mcp/issues/80))

## [2.12.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.11.0...v2.12.0) (2026-03-01)

### :sparkles: Features

* ✨ add code-review skill and OpenSpec specs/tasks ([d39cb01](https://codeberg.org/goern/forgejo-mcp/commit/d39cb013813171142868f6e0ff36576554633b7a))
* ✨ add design doc for Forgejo code review skill ([697e207](https://codeberg.org/goern/forgejo-mcp/commit/697e20794198950d08c2cd007e79adeace5e556e))
* ✨ add OpenSpec changes for Forgejo code review integration ([03c7dc0](https://codeberg.org/goern/forgejo-mcp/commit/03c7dc09e15cb523f62d7a92b52760a6bafa4b13))
* ✨ add usage tracking to code-review skill ([41307db](https://codeberg.org/goern/forgejo-mcp/commit/41307db405cd2d9e26fd5a17b6754a5e5e094617))

### :bug: Fixes

* ✨ add list_pull_request_files/get_pull_request_diff tools, rewrite code-review skill ([19f2034](https://codeberg.org/goern/forgejo-mcp/commit/19f2034bcf6eda4882807d647e3fe9960637da58))
* 🔒️ prevent shell injection in code-review CLI fallback ([8b255f9](https://codeberg.org/goern/forgejo-mcp/commit/8b255f90b370ffaccc7ab206fd0c41ac4196c4db))
* nil pointer deref on resp.StatusCode and flag.Parse() in init() ([dfdb995](https://codeberg.org/goern/forgejo-mcp/commit/dfdb9959fc5102783ecfb5fa75a436bdb749ce67)), closes [#76](https://codeberg.org/goern/forgejo-mcp/issues/76)
* some local leftovers merged ([44ac633](https://codeberg.org/goern/forgejo-mcp/commit/44ac633eb353b8f2af8eba3323174dbf27c7ec85))

### :memo: Documentation

* 📝 document go install known issue and link to [#67](https://codeberg.org/goern/forgejo-mcp/issues/67) ([4388b47](https://codeberg.org/goern/forgejo-mcp/commit/4388b47ed3758be6f30434d594e75008a65a25f4))

### :white_check_mark: Tests

* add race condition reproducer for [#76](https://codeberg.org/goern/forgejo-mcp/issues/76) ([afddf59](https://codeberg.org/goern/forgejo-mcp/commit/afddf59cc451ad7e160437360ce16a86249123c5))

## [2.11.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.10.1...v2.11.0) (2026-02-18)

### :sparkles: Features

* ✨ add --version flag (GNU standard) alongside version subcommand ([6255653](https://codeberg.org/goern/forgejo-mcp/commit/6255653c2ef3b8216df6441b527e284d8a364d7d)), closes [#73](https://codeberg.org/goern/forgejo-mcp/issues/73)
* ✨ add Actions support (dispatch_workflow, list_workflow_runs, get_workflow_run) ([4fea365](https://codeberg.org/goern/forgejo-mcp/commit/4fea365203c90e832925f6e1c30179f47d5f5ce3)), closes [#103](https://codeberg.org/goern/forgejo-mcp/issues/103) [#60](https://codeberg.org/goern/forgejo-mcp/issues/60)

### :bug: Fixes

* 🐛 register actions domain in CLI tool listing ([ebe97a0](https://codeberg.org/goern/forgejo-mcp/commit/ebe97a0096c29788aef1474610613491f4071890))

### :memo: Documentation

* 📝 add Actions tools to README with list_workflow_runs examples ([af4636e](https://codeberg.org/goern/forgejo-mcp/commit/af4636e846868071234fa09525bf022f774be9a2))

## [2.10.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.10.0...v2.10.1) (2026-02-11)

### :bug: Fixes

* 🐛 base64-encode content in create_file and update_file ([#72](https://codeberg.org/goern/forgejo-mcp/issues/72)) ([593eeb8](https://codeberg.org/goern/forgejo-mcp/commit/593eeb832fbefe5d2a4d4c9fb66c1dd1a8529fc5))

### :repeat: Chore

* **deps:** update golang docker tag to v1.26 ([85dca17](https://codeberg.org/goern/forgejo-mcp/commit/85dca175d80f5c7275b732197c11064bbce5ddde))

## [2.10.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.9.1...v2.10.0) (2026-02-10)

### :sparkles: Features

* ✨ add macOS (darwin) release assets ([b63aebc](https://codeberg.org/goern/forgejo-mcp/commit/b63aebcac21b5674a1dfde36e42a75cf4b5d6ce5)), closes [#70](https://codeberg.org/goern/forgejo-mcp/issues/70)

### :memo: Documentation

* add Arch Linux AUR installation options ([94a4370](https://codeberg.org/goern/forgejo-mcp/commit/94a437099efb476e27bd3c9cbde9233f3c722f9d))

## [2.9.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.9.0...v2.9.1) (2026-02-06)

### :bug: Fixes

* 🔧 remove no-op replace directive from go.mod ([5629f7b](https://codeberg.org/goern/forgejo-mcp/commit/5629f7bfcac7ca87d83f6c4c41b1e99581c6a04d)), closes [#67](https://codeberg.org/goern/forgejo-mcp/issues/67)

### :repeat: Chore

* 📦 archive add-global-cli-mode change, sync cli-mode spec ([d505c99](https://codeberg.org/goern/forgejo-mcp/commit/d505c99e4aea76bc52f8821153805060599629ab))
* **deps:** update golang:1.25-alpine docker digest to f6751d8 ([36c3d6a](https://codeberg.org/goern/forgejo-mcp/commit/36c3d6aeb2a2fefd8fdf20f6d9d7270b57bdb844))

## [2.9.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.8.1...v2.9.0) (2026-02-06)

### :sparkles: Features

* ✨ add --cli mode for direct tool invocation ([c08e311](https://codeberg.org/goern/forgejo-mcp/commit/c08e311e69a5f56d6c5625de0534426bfd7ac516))

### :bug: Fixes

* 🐛 release workflow checkout URL and skip-ci suppression ([351e8b7](https://codeberg.org/goern/forgejo-mcp/commit/351e8b7d05663cea472a85b77273b96990d35c80))

### :memo: Documentation

* 📝 add CLI mode proposal (OpenSpec change) ([641b04a](https://codeberg.org/goern/forgejo-mcp/commit/641b04aed71ef06eb0658e6dcfd40f7ec59e9420))
* 📝 add CLI mode section to README ([5e54b1c](https://codeberg.org/goern/forgejo-mcp/commit/5e54b1c5ea61eb115842fcc8f4a31fa169e7c95f))

### :repeat: Chore

* 🔧 switch to redbeard's forgejo-sdk fork ([14cb733](https://codeberg.org/goern/forgejo-mcp/commit/14cb7338ebf2ad1d7ef0f65b9245f88d1bdf9b88))

## [2.8.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.8.0...v2.8.1) (2026-02-06)

### :repeat: Chore

* 📦 archive merge-pull-request openspec change ([194d830](https://codeberg.org/goern/forgejo-mcp/commit/194d8303c4cdb2f8eb9a6bb8bda79204c9a79118))
* **deps:** update golang:1.25-alpine docker digest to f4622e3 ([726e033](https://codeberg.org/goern/forgejo-mcp/commit/726e03365abf1e847b7d48c8c34ffe92cc2e217a))

## [2.8.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.7.0...v2.8.0) (2026-01-31)

### :sparkles: Features

* ✨ add merge_pull_request MCP tool ([e416a4a](https://codeberg.org/goern/forgejo-mcp/commit/e416a4a4084747b5ef60dd6ff5a891d5453401cd)), closes [#54](https://codeberg.org/goern/forgejo-mcp/issues/54)

### :repeat: Chore

* 📦 archive pr-review-tool openspec change ([7b3232a](https://codeberg.org/goern/forgejo-mcp/commit/7b3232a50ccbf0cd34495a1a26f6ca899ebb500c))

## [2.7.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.6.1...v2.7.0) (2026-01-30)

### :sparkles: Features

* ✨ add write-side PR review tools ([578643c](https://codeberg.org/goern/forgejo-mcp/commit/578643ccf4e6a9875d8f24d2870de2ab88d45619)), closes [#59](https://codeberg.org/goern/forgejo-mcp/issues/59)

## [2.6.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.6.0...v2.6.1) (2026-01-30)

### :bug: Fixes

* 🐛 show module version when installed via `go install` ([c80dbfd](https://codeberg.org/goern/forgejo-mcp/commit/c80dbfd55a849bcd6c3ae38d838f9719d25199a3))

## [2.6.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.5.1...v2.6.0) (2026-01-30)

### :sparkles: Features

* ✨ add version subcommand with build-time git info ([433446b](https://codeberg.org/goern/forgejo-mcp/commit/433446bfb61d95c57602341189aaf878cccaa74f))

### :bug: Fixes

* 🐛 use SemVer-compliant version format (-dev+commit) ([3b2bbbb](https://codeberg.org/goern/forgejo-mcp/commit/3b2bbbbef5599d8ab73cdcc566fd3473449ab2cb))

## [2.5.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.5.0...v2.5.1) (2026-01-30)

### :bug: Fixes

* 🐛 adapt to mcp-go v0.43.2 breaking change in CallToolParams.Arguments ([a896e70](https://codeberg.org/goern/forgejo-mcp/commit/a896e70081067bf3261dc8e229a4292366204ecf))

### :repeat: Chore

* 📝 add OpenSpec proposal and design for PR review tools ([#59](https://codeberg.org/goern/forgejo-mcp/issues/59)) ([9475c00](https://codeberg.org/goern/forgejo-mcp/commit/9475c002ad402648d94a5b7e1e1a41c018b6ae1f))
* 🚀 add OpenSpec workflow, beads issue tracker, and merge PR proposal ([b469158](https://codeberg.org/goern/forgejo-mcp/commit/b46915894402e1667b6a04fc7229af5efda03998))
* 🚀 more claude config ([f420446](https://codeberg.org/goern/forgejo-mcp/commit/f420446dd4d1a2821b74e38437a1713475555933))
* **deps:** update alpine:edge docker digest to 9a341ff ([63afe57](https://codeberg.org/goern/forgejo-mcp/commit/63afe574fd80d19dfc82b5bef97ad51db9be5308))
* **deps:** update golang:1.25-alpine docker digest to 660f0b8 ([a799cb8](https://codeberg.org/goern/forgejo-mcp/commit/a799cb8e619d017582a5b5025cde09b335f19087))
* **deps:** update golang:1.25-alpine docker digest to 98e6cff ([5379f45](https://codeberg.org/goern/forgejo-mcp/commit/5379f455a1b066729da44faa7cf8e7ab2958b4fa))
* **deps:** update golang:1.25-alpine docker digest to 9f7db8d ([3c5b5cb](https://codeberg.org/goern/forgejo-mcp/commit/3c5b5cba298eb9ae941d2b260ce40a355291acbb))
* **deps:** update golang:1.25-alpine docker digest to d9b2e14 ([e798735](https://codeberg.org/goern/forgejo-mcp/commit/e798735c88c8865433d0fdaccdb5ec4edf24f963))
* **deps:** update golang:1.25-alpine docker digest to e689855 ([1d1c35b](https://codeberg.org/goern/forgejo-mcp/commit/1d1c35bb60de67d7eaea3600c0ec347944f33fc3))

## [2.5.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.4.2...v2.5.0) (2026-01-06)

### :sparkles: Features

* **pull:** add pull request reviews and review comments support ([f2ff5be](https://codeberg.org/goern/forgejo-mcp/commit/f2ff5beef584e3ffb5d2e45d07d0822fab511487))

### :memo: Documentation

* update README with new pull request review tools ([f0c218f](https://codeberg.org/goern/forgejo-mcp/commit/f0c218f38aa2ef1e4a85818b2faeb92f502db0ac))

## [2.4.2](https://codeberg.org/goern/forgejo-mcp/compare/v2.4.1...v2.4.2) (2025-12-30)

### :bug: Fixes

* add build tag to wiki package for Nix build compatibility ([7b7536a](https://codeberg.org/goern/forgejo-mcp/commit/7b7536a10d813cc9fac126b80b30508c1bf72d05)), closes [#47](https://codeberg.org/goern/forgejo-mcp/issues/47)

### :memo: Documentation

* restructure documentation for users and developers ([7e527e0](https://codeberg.org/goern/forgejo-mcp/commit/7e527e0acfe5dc7dd36079a1dae9a898139f6aa0))
* simplify AGENTS.md and reference DEVELOPER.md ([e294aa3](https://codeberg.org/goern/forgejo-mcp/commit/e294aa316276a7af2036a91f61a128b914d50a1a))

## [2.4.1](https://codeberg.org/goern/forgejo-mcp/compare/v2.4.0...v2.4.1) (2025-12-29)

### :bug: Fixes

* add /v2 suffix to module path for go install compatibility ([2e2604d](https://codeberg.org/goern/forgejo-mcp/commit/2e2604dd73465d57b05682775b320b544245d98e))

## [2.4.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.3.0...v2.4.0) (2025-12-29)

### :sparkles: Features

* enable `go install` support ([cf9f6d3](https://codeberg.org/goern/forgejo-mcp/commit/cf9f6d3a5bba2f1da6970123896a1198ebef31ae)), closes [#49](https://codeberg.org/goern/forgejo-mcp/issues/49)

### :repeat: Chore

* reconfig gitignore ([4e657b2](https://codeberg.org/goern/forgejo-mcp/commit/4e657b2e31e6261897b9d5bd43a47a9a565b83f6))

## [2.3.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.2.0...v2.3.0) (2025-12-29)

### :sparkles: Features

* **issue:** add comment management operations ([708392b](https://codeberg.org/goern/forgejo-mcp/commit/708392b0f4293cc73dcbecdcab90bc4bba9b656a))
* **pull:** add update_pull_request tool ([81fb6ac](https://codeberg.org/goern/forgejo-mcp/commit/81fb6ac83147c89245ab4400395f78b975dae1d1))

### :bug: Fixes

* release configuration ([193029c](https://codeberg.org/goern/forgejo-mcp/commit/193029cf9ff95a0c1718b338143d7730c6a3e916))

### :memo: Documentation

* add projects support plan and AI agent configuration ([c98ee59](https://codeberg.org/goern/forgejo-mcp/commit/c98ee59c29a67d07a81f44e8687e8143e4bbb01f)), closes [#42](https://codeberg.org/goern/forgejo-mcp/issues/42)
* add wiki support implementation plan ([79d13bb](https://codeberg.org/goern/forgejo-mcp/commit/79d13bbb5458b3456016f123c196fa480a0a8cc7))

### :zap: Refactor

* **mcp:** optimize tool definitions for token efficiency ([06d0ece](https://codeberg.org/goern/forgejo-mcp/commit/06d0ece1103b177dff6ef49115655b0e370eb376))

### :repeat: Chore

* **deps:** update alpine:edge docker digest to ea71a03 ([be13f1f](https://codeberg.org/goern/forgejo-mcp/commit/be13f1fa9b38c129f8d68650b8e5cca623bc595f))
* **deps:** update golang:1.25-alpine docker digest to 06cdd34 ([f0df0a3](https://codeberg.org/goern/forgejo-mcp/commit/f0df0a371d3e734e2a6a71916570b763a74fcc67))
* **deps:** update golang:1.25-alpine docker digest to 182059d ([c436e8a](https://codeberg.org/goern/forgejo-mcp/commit/c436e8abfc030bb2ff0eb7c6746eb0c465894949))
* **deps:** update golang:1.25-alpine docker digest to 2611181 ([ad1add3](https://codeberg.org/goern/forgejo-mcp/commit/ad1add302b65ea57fc36c8eec2bc4a78957100de))
* **deps:** update golang:1.25-alpine docker digest to 352f1ef ([48c9080](https://codeberg.org/goern/forgejo-mcp/commit/48c90805ef617f9f2e8f85f241bab88844e29c22))
* **deps:** update golang:1.25-alpine docker digest to 3587db7 ([1999fd6](https://codeberg.org/goern/forgejo-mcp/commit/1999fd6566c212bc5d728c99a58518c31974f302))
* **deps:** update golang:1.25-alpine docker digest to 6104e2b ([4f5225b](https://codeberg.org/goern/forgejo-mcp/commit/4f5225b091e40dc715f8b216cc97395060b17760))
* **deps:** update golang:1.25-alpine docker digest to 7256733 ([da02a42](https://codeberg.org/goern/forgejo-mcp/commit/da02a426062684df4167897a5e0f6fc36328d6fe))
* **deps:** update golang:1.25-alpine docker digest to 8280f72 ([1353798](https://codeberg.org/goern/forgejo-mcp/commit/13537983dad77d5756e160e3b62af7ccf2b2f91c))
* **deps:** update golang:1.25-alpine docker digest to 8b6b77a ([cbbaeb9](https://codeberg.org/goern/forgejo-mcp/commit/cbbaeb95139ee185a4e01a5132db3246db9a22a5))
* **deps:** update golang:1.25-alpine docker digest to a86c313 ([dceb9f5](https://codeberg.org/goern/forgejo-mcp/commit/dceb9f56e6a95e577eeeb0104338080b348fc910))
* **deps:** update golang:1.25-alpine docker digest to ac09a5f ([44ab927](https://codeberg.org/goern/forgejo-mcp/commit/44ab927a296ad03e9823c12faa67a8fb695c0631))
* **deps:** update golang:1.25-alpine docker digest to aee43c3 ([7ec667b](https://codeberg.org/goern/forgejo-mcp/commit/7ec667bf38c7b59df3effabfff823466b53c35e7))
* **deps:** update golang:1.25-alpine docker digest to d3f0cf7 ([8d32231](https://codeberg.org/goern/forgejo-mcp/commit/8d32231338c0c9fc7370c8db8190a257c5f3a76a))
* **deps:** update golang:1.25-alpine docker digest to ecb8038 ([c6ec90d](https://codeberg.org/goern/forgejo-mcp/commit/c6ec90d023a57e56ad56b2a48cc7c2d1d256e1de))
* remove unused roo configuration ([4121a50](https://codeberg.org/goern/forgejo-mcp/commit/4121a50f9358e4ea3b5bb3a57e9c438fc7957769))

## [2.2.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.1.0...v2.2.0) (2025-10-07)

### :sparkles: Features

* deprecate GITEA_* environment variables in favor of FORGEJO_* ([d7c54ac](https://codeberg.org/goern/forgejo-mcp/commit/d7c54acae957ae0408e9e951e93e3308a1ba6630))
* implement comprehensive MCP server logging improvements ([97fce8f](https://codeberg.org/goern/forgejo-mcp/commit/97fce8fa0beb4a713d291d810adcb500734e58e2))

### :memo: Documentation

* update README.md to use forgejo.example.org instead of forgejo.org ([d760b2c](https://codeberg.org/goern/forgejo-mcp/commit/d760b2c4c22fb3db48168d511d2558e2ecb10120))

### :zap: Refactor

* replace host/port flags with url and separate sse-port ([2d59d29](https://codeberg.org/goern/forgejo-mcp/commit/2d59d2957213de57e4dffec5dd95babf1c0d3d82))

### :repeat: Chore

* **deps:** update golang docker tag to v1.25 ([b0a4c71](https://codeberg.org/goern/forgejo-mcp/commit/b0a4c71a9dc13a8ac103534b43bdf2898df65a2f))
* **deps:** update golang:1.24-alpine docker digest to c8c5f95 ([4d335c6](https://codeberg.org/goern/forgejo-mcp/commit/4d335c6c271b298c171bb55e0b145f64e2ba28b1))
* **deps:** update golang:1.24-alpine docker digest to daae04e ([df47a38](https://codeberg.org/goern/forgejo-mcp/commit/df47a38b78319d8d34d9643bf602c52c88ea812a))
* **deps:** update golang:1.24-alpine docker digest to ddf5200 ([fc69200](https://codeberg.org/goern/forgejo-mcp/commit/fc692001d042e9add0e3b5f73bf015e10f20684c))
* **deps:** update golang:1.25-alpine docker digest to 2ad042d ([bcb65c4](https://codeberg.org/goern/forgejo-mcp/commit/bcb65c4907a0aed33f3ac72b4b309f30fb06c020))
* **deps:** update golang:1.25-alpine docker digest to b6ed3fd ([cc440cf](https://codeberg.org/goern/forgejo-mcp/commit/cc440cf3135de1bdf333bb845a27f21feeb8bd81))
* **deps:** update golang:1.25-alpine docker digest to f18a072 ([ce5dd65](https://codeberg.org/goern/forgejo-mcp/commit/ce5dd6530f285dcdc8c3444cb37b09dcc598f629))
* remove air part from Makefile ([2bba853](https://codeberg.org/goern/forgejo-mcp/commit/2bba8531a962c06b87c921e58ee43d0e727fd397))

## [2.1.0](https://codeberg.org/goern/forgejo-mcp/compare/v2.0.0...v2.1.0) (2025-07-01)

### :sparkles: Features

* add owner/organization support for repository creation ([8acc73f](https://codeberg.org/goern/forgejo-mcp/commit/8acc73fdcfbb9d1f265acfb69d83089110e25e06)), closes [#17](https://codeberg.org/goern/forgejo-mcp/issues/17)

### :repeat: Chore

* **deps:** update golang:1.24-alpine docker digest to 68932fa ([29d9359](https://codeberg.org/goern/forgejo-mcp/commit/29d93596e7c0d3a04ad00c2d4aa9dc2f69b85acc))
* **deps:** update golang:1.24-alpine docker digest to b4f875e ([2927727](https://codeberg.org/goern/forgejo-mcp/commit/2927727951b1879fc113db34aed7c72f3470b89e))
* **deps:** update golang:1.24-alpine docker digest to ef18ee7 ([97bff39](https://codeberg.org/goern/forgejo-mcp/commit/97bff393bd2aeabc5f6ab4f18159926488c42bf0))

## 2.0.0 (2025-04-24)                                                                                                                                                                                                           
                                                                                                                                                                                                                                       
### ✨  Features                                                                                                                                                                                                                       
                                                                                                                                                                                                                                       
    * rebase on https://codeberg.org/fraschm98/forgejo-mcp (9e8edcd (https://codeberg.org/goern/forgejo-mcp/commit/9e8edcd5514c5808798239c09579f390d350082f))

## [1.2.0](https://codeberg.org/goern/forgejo-mcp/compare/v1.1.0...v1.2.0) (2025-04-09)

### :sparkles: Features

- add smithery.ai integration ([4a46279](https://codeberg.org/goern/forgejo-mcp/commit/4a462797690f0c1b81f1ed83bed1853b7dfb1861))

### :bug: Fixes

- release pipeline sequence ([7ebc987](https://codeberg.org/goern/forgejo-mcp/commit/7ebc987c741cad5271eeb1be34ef82bcded2654d))

## [1.1.0](https://codeberg.org/goern/forgejo-mcp/compare/v1.0.0...v1.1.0) (2025-04-09)

### :sparkles: Features

- add a project logo ([8dac350](https://codeberg.org/goern/forgejo-mcp/commit/8dac3505d31046f23eb4de9744d888c307e9432b))
- **api:** add detailed schema for update_issue endpoint 🎯🛠️✨ ([9199474](https://codeberg.org/goern/forgejo-mcp/commit/919947445ce7dd82264d2405d55dd5ee84208b07))

### :bug: Fixes

- the changelog ([483f544](https://codeberg.org/goern/forgejo-mcp/commit/483f5441a585ecced82ff769fc647a96fb4fe136))

### :repeat: Chore

- just small refactorings ([5437bcc](https://codeberg.org/goern/forgejo-mcp/commit/5437bcce9c15741fea5df54d0df3b46a0e17b063))
- **release:** 1.1.0-alpha.1 [skip ci] ([ef473df](https://codeberg.org/goern/forgejo-mcp/commit/ef473df089351228342382548744de781ae98a7b))
- **release:** 1.1.0-alpha.2 [skip ci] ([458d31c](https://codeberg.org/goern/forgejo-mcp/commit/458d31cc15e29eb638381cdf619a7e2ddb275e45))
- **release:** 1.1.0-alpha.3 [skip ci] ([c53674e](https://codeberg.org/goern/forgejo-mcp/commit/c53674e4fa83b13f3b432889e31f0fbb0dcff876))

## 1.0.0 (2025-04-08)

### :sparkles: Features

- add stdio and sse MCP server ([38212fa](https://codeberg.org/goern/forgejo-mcp/commit/38212fabbe6b7a2e4cfe82d2bb8289c3a9ef97ed))
- consolidate T-016 implementation ([5afe6fd](https://codeberg.org/goern/forgejo-mcp/commit/5afe6fdc1b966114cc029a33d64e3fc46256965c))
- extend codeberg issue interface with validation and metadata support ([a426ec5](https://codeberg.org/goern/forgejo-mcp/commit/a426ec580cfe2dcb1f5062215f6aa2aac67ffdea))
- **issue-mgmt:** enhance getIssue command with extended metadata and caching ([13d183e](https://codeberg.org/goern/forgejo-mcp/commit/13d183e577994292c10eceb08f0d4cd7e14c31c5))
- **issue:** enhance getIssue with metadata and caching ([fcc8779](https://codeberg.org/goern/forgejo-mcp/commit/fcc8779c96f361bd9fa9a881297dc025c9004915))

### :bug: Fixes

- **build:** resolve TypeScript build errors ([4d125da](https://codeberg.org/goern/forgejo-mcp/commit/4d125da79db731f5c0ad7fa26b883e727c8c3143))
- improve error handling and rollback in CodebergService ([938bd54](https://codeberg.org/goern/forgejo-mcp/commit/938bd54f4595e1df4ede5b2eb235a0723556a734))

### :memo: Documentation

- add a screenshot of http server ([6ae7ebe](https://codeberg.org/goern/forgejo-mcp/commit/6ae7ebe1030d372646e38b59e4361d698ba16fc3))
- add development cost information ([6985d37](https://codeberg.org/goern/forgejo-mcp/commit/6985d37a4859bca5d6dca639affa631c94f0728a))
- **issue-mgmt:** analyze existing code structure and capabilities ([66a19df](https://codeberg.org/goern/forgejo-mcp/commit/66a19df1102fa38c974fef1344a99948ab8bbce7))
- update the feature planning ([8150b37](https://codeberg.org/goern/forgejo-mcp/commit/8150b37a220e4ad01d3c720734e0091e2f1889a1))
- update the README ([e2146be](https://codeberg.org/goern/forgejo-mcp/commit/e2146be2955ffd595821132b6e8113a3b6d7bd65))

### :zap: Refactor

- move TYPES to dedicated file to resolve circular dependency ([949400c](https://codeberg.org/goern/forgejo-mcp/commit/949400cff1bec330c47a49daaedbf0854fa2388b))

### :repeat: Chore

- the big rename ([a6168b8](https://codeberg.org/goern/forgejo-mcp/commit/a6168b879f880415769e5e519958ff90b4df7a29))
