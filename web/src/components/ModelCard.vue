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
    trainingBytes: {
        type: Number,
        default: null,
    },
});

const emit = defineEmits(["delete", "open"]);

function formatTrainingSize(bytes) {
    if (bytes == null) {
        return "—";
    }
    if (bytes < 1024 * 1024) {
        return `${(bytes / 1024).toFixed(1)} КБ`;
    }
    return `${(bytes / (1024 * 1024)).toFixed(2)} МиБ`;
}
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
            <p class="model-id">
                Обучающий объём: {{ formatTrainingSize(trainingBytes) }}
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
