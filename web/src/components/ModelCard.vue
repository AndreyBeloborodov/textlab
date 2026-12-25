<script setup>
defineProps({
    model: {
        type: Object,
        required: true,
    },
    deleting: {
        type: Boolean,
        default: false,
    },
    disabled: {
        type: Boolean,
        default: false,
    },
});

const emit = defineEmits(["delete", "open"]);
</script>

<template>
    <article class="model-card">
        <div class="model-info">
            <h2>{{ model.name }}</h2>

            <p class="model-id">
                ID: {{ model.id }}
            </p>
            <p class="model-id">
                Алгоритм: {{ model.algorithm_id }}
            </p>
        </div>

        <div class="model-actions">
            <button
                type="button"
                class="secondary-button"
                @click="emit('open')"
            >
                Открыть
            </button>

            <button
                type="button"
                class="delete-button"
                :disabled="disabled"
                @click="emit('delete')"
            >
                {{ deleting ? "Удаление..." : "Удалить" }}
            </button>
        </div>
    </article>
</template>
