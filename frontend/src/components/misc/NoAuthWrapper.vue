<template>
	<div class="no-auth-wrapper">
		<div class="noauth-container">
			<section
				class="brand-panel"
				:class="{ 'has-message': motd !== '' }"
			>
				<Message
					v-if="motd !== ''"
					class="brand-motd"
				>
					{{ motd }}
				</Message>
				<div class="brand-content">
					<div class="brand-logo-card">
						<img
							src="/images/jj-logo.jpg"
							alt="JJ Software logo"
							class="brand-logo-img"
						>
					</div>
					<h1 class="brand-title">
						JJ TaskFlow
					</h1>
					<p class="brand-subtitle">
						Plan projects, assign tasks across your team, and track progress effortlessly.
					</p>
				</div>
				<div class="brand-footer">
					<h2 class="image-title">
						{{ $t("misc.welcomeBack") }}
					</h2>
					<p class="brand-credit">
						Built by JJ Software
					</p>
				</div>
			</section>
			<main
				id="main-content"
				tabindex="-1"
				class="content"
			>
				<div class="form-shell">
					<Logo
						class="mobile-logo"
						width="200"
						height="58"
					/>
					<h2
						v-if="title"
						class="title"
					>
						{{ title }}
					</h2>
					<ApiConfig v-if="shouldShowApiConfig" />
					<Message
						v-if="motd !== ''"
						class="is-hidden-tablet mbe-4"
					>
						{{ motd }}
					</Message>
					<slot />
				</div>
				<Legal class="legal-footer" />
			</main>
		</div>
	</div>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'

import Logo from '@/components/home/Logo.vue'
import Message from '@/components/misc/Message.vue'
import Legal from '@/components/misc/Legal.vue'
import ApiConfig from '@/components/misc/ApiConfig.vue'

import { useTitle } from '@/composables/useTitle'
import { useConfigStore } from '@/stores/config'
import { isDesktopApp } from '@/helpers/desktopAuth'

const props = withDefaults(
	defineProps<{
		showApiConfig?: boolean;
	}>(),
	{
		showApiConfig: false,
	},
)

const isDesktop = isDesktopApp()
const hasStoredApiUrl = isDesktop && localStorage.getItem('API_URL') !== null
const shouldShowApiConfig = computed(() => props.showApiConfig && (!isDesktop || hasStoredApiUrl))

const configStore = useConfigStore()
const motd = computed(() => configStore.motd)

const route = useRoute()
const { t } = useI18n({ useScope: 'global' })
const title = computed(() =>
	route.meta?.title ? t(route.meta.title as string) : '',
)
useTitle(() => title.value)
</script>

<style lang="scss" scoped>
.no-auth-wrapper {
	inline-size: 100%;
	min-block-size: 100vh;
	margin: 0;
	padding: 0;
	background: var(--white);
}

.noauth-container {
	inline-size: 100%;
	min-block-size: 100vh;
	display: flex;
	align-items: stretch;
	background-color: var(--white);
}

.brand-panel {
	inline-size: 52%;
	min-block-size: 100vh;
	padding: 3rem 3.5rem;
	display: flex;
	flex-direction: column;
	justify-content: center;
	align-items: center;
	text-align: center;
	position: relative;
	overflow: hidden;
	color: #ffffff;
	background:
		radial-gradient(circle at 12% 18%, rgba(250, 204, 21, 0.22), transparent 42%),
		radial-gradient(circle at 88% 80%, rgba(16, 185, 129, 0.24), transparent 46%),
		linear-gradient(145deg, #0b1636 0%, #0f294a 52%, #064e3b 100%);

	@media screen and (max-width: $tablet) {
		display: none;
	}
}

.brand-motd,
.brand-content,
.brand-footer {
	position: relative;
	z-index: 1;
}

.brand-content {
	display: flex;
	flex-direction: column;
	align-items: center;
	max-inline-size: 460px;
}

.brand-logo-card {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 132px;
	block-size: 132px;
	padding: 10px;
	border-radius: 24px;
	background: #ffffff;
	box-shadow: 0 18px 40px rgba(0, 0, 0, 0.28);
	margin-block-end: 1.75rem;
}

.brand-logo-img {
	inline-size: 100%;
	block-size: 100%;
	object-fit: contain;
	border-radius: 14px;
}

.brand-title {
	font-family: $vikunja-font;
	font-size: 2.75rem;
	font-weight: 800;
	letter-spacing: -0.025em;
	line-height: 1.1;
	color: #ffffff;
	margin-block-end: 0.75rem;
}

.brand-subtitle {
	font-size: 1.08rem;
	line-height: 1.6;
	color: rgba(255, 255, 255, 0.84);
}

.brand-footer {
	display: flex;
	flex-direction: column;
	align-items: center;
	gap: 0.25rem;
	margin-block-start: 2.5rem;
}

.image-title {
	color: #ffffff;
	font-size: 2rem;
	font-weight: 700;
	line-height: 1.2;
}

.brand-credit {
	font-size: 0.9rem;
	color: rgba(255, 255, 255, 0.72);
	letter-spacing: 0.03em;
}

.content {
	inline-size: 48%;
	min-block-size: 100vh;
	padding: 2.5rem 3rem 1.75rem;
	display: flex;
	flex-direction: column;
	justify-content: center;
	background: var(--white);
	position: relative;

	@media screen and (max-width: $tablet) {
		inline-size: 100%;
		padding: 2rem 1.5rem 1.5rem;
	}
}

.form-shell {
	inline-size: 100%;
	max-inline-size: 420px;
	margin-inline: auto;
	margin-block: auto;
}

.mobile-logo {
	display: none;
	margin-block-end: 1.5rem;

	@media screen and (max-width: $tablet) {
		display: inline-flex;
	}
}

.legal-footer {
	margin-block-start: 1.5rem;
	text-align: center;
}
</style>
