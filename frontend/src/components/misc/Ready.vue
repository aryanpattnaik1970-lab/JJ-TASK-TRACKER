<template>
	<!-- This is a workaround to get the sw to "see" the to-be-cached version of the offline background image -->
	<div
		class="offline"
		style="height: 0;width: 0;"
	/>
	<div
		v-if="!online"
		class="app offline"
	>
		<div class="offline-message">
			<h1 class="title">
				{{ $t('offline.title') }}
			</h1>
			<p>{{ $t('offline.text') }}</p>
		</div>
	</div>
	<template v-else-if="baseStore.ready">
		<slot />
	</template>
	<section v-else-if="baseStore.error !== ''">
		<NoAuthWrapper>
			<Message
				v-if="baseStore.error === ERROR_RATE_LIMITED"
				variant="danger"
				class="mbe-4"
			>
				{{ $t('ready.rateLimited') }}
			</Message>
			<template v-else>
				<p v-if="baseStore.error === ERROR_NO_API_URL">
					{{ $t('ready.noApiUrlConfigured') }}
				</p>
				<Message
					v-else
					variant="danger"
					class="mbe-4"
				>
					<p>
						{{ $t('ready.errorOccured') }}<br>
						{{ baseStore.error }}
					</p>
					<p>
						{{ $t('ready.checkApiUrl') }}
					</p>
				</Message>
				<ApiConfig
					:configure-open="true"
					@foundApi="baseStore.loadApp()"
				/>
			</template>
		</NoAuthWrapper>
	</section>
	<CustomTransition name="fade">
		<section
			v-if="baseStore.loading"
			class="vikunja-loading"
		>
			<img
				src="/images/jj-logo.jpg"
				alt="JJ Software logo"
				class="splash-logo-mark"
			>
			<span class="logo-text">JJ TaskFlow</span>
			<p>
				<span class="loader-container is-loading-small is-loading" />
				{{ $t('ready.loading') }}
			</p>
		</section>
	</CustomTransition>
</template>

<script lang="ts" setup>
import ApiConfig from '@/components/misc/ApiConfig.vue'
import Message from '@/components/misc/Message.vue'
import CustomTransition from '@/components/misc/CustomTransition.vue'
import NoAuthWrapper from '@/components/misc/NoAuthWrapper.vue'

import {ERROR_NO_API_URL} from '@/helpers/checkAndSetApiUrl'

import {useOnline} from '@/composables/useOnline'
import {ERROR_RATE_LIMITED, useBaseStore} from '@/stores/base'

const online = useOnline()
const baseStore = useBaseStore()
</script>

<style lang="scss" scoped>
// stylelint-disable no-invalid-position-declaration

.vikunja-loading {
	display: flex;
	justify-content: center;
	align-items: center;
	block-size: 100vh;
	inline-size: 100vw;
	flex-direction: column;
	position: fixed;
	inset-block-start: 0;
	inset-inline-start: 0;
	inset-block-end: 0;
	inset-inline-end: 0;
	background: var(--grey-100);
	z-index: 99;
}

.splash-logo-mark {
	inline-size: 120px;
	block-size: 120px;
	object-fit: contain;
	background: #ffffff;
	border-radius: 20px;
	padding: 8px;
	margin-block-end: 0.85rem;
	box-shadow: 0 8px 24px rgba(15, 23, 42, 0.08);
	border: 1px solid rgba(15, 23, 42, 0.06);
}

.logo-text {
	margin-block-end: 1rem;
	font-family: $vikunja-font;
	font-size: 2rem;
	font-weight: 800;
	letter-spacing: -0.02em;
	color: var(--logo-text-color, var(--grey-800));
}

.loader-container {
	margin-inline-end: 1rem;

	&.is-loading::after {
		border-inline-start-color: var(--grey-400);
		border-block-end-color: var(--grey-400);
	}
}

.offline {
	background: url('@/assets/llama-nightscape.jpg') no-repeat center;
	background-size: cover;
	block-size: 100vh;
}

.offline-message {
	text-align: center;
	position: absolute;
	inline-size: 100vw;
	inset-block-end: 5vh;
	color: $white;
	padding: 0 1rem;
}

.title {
	text-align: center;
	color: $white;
	font-weight: 700 !important;
	font-size: 1.5rem;
}
</style>
