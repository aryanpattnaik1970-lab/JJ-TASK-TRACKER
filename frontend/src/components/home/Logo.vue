<script setup lang="ts">
import { computed } from 'vue'
import { useColorScheme } from '@/composables/useColorScheme'

const { isDark } = useColorScheme()

const CustomLogo = computed(() => {
	const lightLogo = window.CUSTOM_LOGO_URL
	const darkLogo = window.CUSTOM_LOGO_URL_DARK

	if (!lightLogo && !darkLogo) return ''
	if (!darkLogo) return lightLogo
	if (!lightLogo) return darkLogo

	return isDark.value ? darkLogo : lightLogo
})
</script>

<template>
	<div class="logo-brand">
		<template v-if="!CustomLogo">
			<img
				src="/images/jj-logo.jpg"
				alt="JJ Software logo"
				class="logo-mark"
			>
			<span class="logo-text">JJ TaskFlow</span>
		</template>
		<img
			v-else
			:src="CustomLogo"
			alt="JJ TaskFlow"
			class="logo"
		>
	</div>
</template>

<style lang="scss" scoped>
.logo-brand {
	display: inline-flex;
	align-items: center;
	gap: 0.55rem;
	max-block-size: 48px;
}

.logo-mark {
	inline-size: 36px;
	block-size: 36px;
	object-fit: contain;
	background: #ffffff;
	border-radius: 8px;
	border: 1px solid rgba(15, 23, 42, 0.08);
	box-shadow: 0 1px 2px rgba(15, 23, 42, 0.06);
	padding: 2px;
	flex-shrink: 0;
}

.logo {
	color: var(--logo-text-color);
	max-inline-size: 168px;
	max-block-size: 48px;
}

.logo-text {
	color: var(--logo-text-color);
	font-family: $vikunja-font;
	font-size: 1.25rem;
	font-weight: 800;
	letter-spacing: -0.02em;
	line-height: 1.1;
	white-space: nowrap;
}
</style>
