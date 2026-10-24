<script setup>
defineProps({
    subtitle: {
        type: String,
        default: "Личный кабинет",
    },
    loggingOut: {
        type: Boolean,
        default: false,
    },
});

const emit = defineEmits(["logout"]);
</script>

<template>
    <header class="cabinet-header">
        <div>
            <div class="logo">textlab</div>

            <p class="subtitle">
                {{ subtitle }}
            </p>
        </div>

        <button
            type="button"
            class="logout-button"
            :disabled="loggingOut"
            @click="emit('logout')"
        >
            {{ loggingOut ? "Выход..." : "Выйти" }}
        </button>
    </header>
</template>
