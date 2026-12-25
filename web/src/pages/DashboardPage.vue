<script setup>
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";

import AppHeader from "../components/AppHeader.vue";
import ModelCard from "../components/ModelCard.vue";

import { logout } from "../services/auth.js";
    
import {
    getModels,
    getAlgorithms,
    getTrainingSummaries,
    createModel,
    deleteModel,
} from "../services/models.js";

const router = useRouter();

const models = ref([]);
const modelsLoading = ref(false);
const modelsError = ref("");
const trainingTotals = ref({});
const trainingTotalsError = ref("");

const algorithms = ref([]);
const algorithmsLoading = ref(false);
const algorithmsError = ref("");

const newModelName = ref("");
const newAlgorithmID = ref("");
const creatingModel = ref(false);
const createError = ref("");

const deletingModelID = ref(null);
const loggingOut = ref(false);

function openModel(model) {
    router.push({
        name: "model",
        params: {
            id: model.id,
        },
    });
}

async function loadModels() {
    modelsLoading.value = true;
    modelsError.value = "";

    try {
        models.value = await getModels();
    } catch (err) {
        modelsError.value =
            err.message || "Не удалось загрузить модели.";
    } finally {
        modelsLoading.value = false;
    }
}

async function loadAlgorithms() {
    algorithmsLoading.value = true;
    algorithmsError.value = "";

    try {
        algorithms.value = await getAlgorithms();
        if (!algorithms.value.some((item) => item.id === newAlgorithmID.value)) {
            newAlgorithmID.value = algorithms.value[0]?.id ?? "";
        }
    } catch (err) {
        algorithmsError.value =
            err.message || "Не удалось загрузить список алгоритмов.";
    } finally {
        algorithmsLoading.value = false;
    }
}

async function loadTrainingTotals() {
    trainingTotalsError.value = "";

    try {
        const summaries = await getTrainingSummaries();
        trainingTotals.value = Object.fromEntries(
            summaries.map((item) => [item.model_id, item.total_input_bytes]),
        );
    } catch (err) {
        trainingTotalsError.value =
            err.message || "Не удалось загрузить объём обучающих данных.";
    }
}

async function submitCreateModel() {
    createError.value = "";

    const name = newModelName.value.trim();

    if (!name) {
        createError.value = "Введи название модели.";
        return;
    }

    if (!newAlgorithmID.value) {
        createError.value = "Выбери алгоритм для модели.";
        return;
    }

    if (creatingModel.value) {
        return;
    }

    creatingModel.value = true;

    try {
        const model = await createModel(name, newAlgorithmID.value);

        models.value.push(model);
        newModelName.value = "";
    } catch (err) {
        createError.value =
            err.message || "Не удалось создать модель.";
    } finally {
        creatingModel.value = false;
    }
}

async function removeModel(model) {
    const confirmed = window.confirm(
        `Удалить модель «${model.name}»?`,
    );

    if (!confirmed || deletingModelID.value !== null) {
        return;
    }

    deletingModelID.value = model.id;
    modelsError.value = "";

    try {
        await deleteModel(model.id);

        models.value = models.value.filter(
            (item) => item.id !== model.id,
        );
    } catch (err) {
        modelsError.value =
            err.message || "Не удалось удалить модель.";
    } finally {
        deletingModelID.value = null;
    }
}

async function handleLogout() {
    if (loggingOut.value) {
        return;
    }

    loggingOut.value = true;

    try {
        await logout();
        await router.replace({ name: "login" });
    } finally {
        loggingOut.value = false;
    }
}

onMounted(() => {
    loadModels();
    loadAlgorithms();
    loadTrainingTotals();
});
</script>

<template>
    <main class="page">
        <section class="cabinet-card">
            <AppHeader
                subtitle="Личный кабинет"
                :logging-out="loggingOut"
                @logout="handleLogout"
            />

            <div class="cabinet-content">
                <div class="section-heading">
                    <div>
                        <h1>Мои модели</h1>

                        <p class="section-description">
                            Создавай и управляй своими текстовыми моделями.
                        </p>
                    </div>

                    <span class="model-count">
                        {{ models.length }}
                    </span>
                </div>

                <form
                    class="create-model-form"
                    @submit.prevent="submitCreateModel"
                >
                    <div class="field">
                        <label for="model-name">
                            Название новой модели
                        </label>

                        <input
                            id="model-name"
                            v-model="newModelName"
                            type="text"
                            placeholder="Например, Моя первая модель"
                            required
                            :disabled="creatingModel"
                        >
                    </div>

                    <div class="field">
                        <label for="model-algorithm">Алгоритм</label>
                        <select
                            id="model-algorithm"
                            v-model="newAlgorithmID"
                            required
                            :disabled="creatingModel || algorithmsLoading || algorithms.length === 0"
                        >
                            <option value="" disabled>
                                {{
                                    algorithmsLoading
                                        ? "Загружаем алгоритмы..."
                                        : algorithmsError
                                            ? "Не удалось загрузить алгоритмы"
                                            : "Выбери алгоритм"
                                }}
                            </option>
                            <option
                                v-for="item in algorithms"
                                :key="item.id"
                                :value="item.id"
                            >
                                {{ item.name }}
                            </option>
                        </select>
                        <p v-if="algorithmsError" class="error" role="alert">
                            {{ algorithmsError }}
                        </p>
                    </div>

                    <button
                        type="submit"
                        class="submit-button create-button"
                        :disabled="creatingModel || algorithmsLoading || algorithms.length === 0"
                    >
                        {{
                            creatingModel
                                ? "Создание..."
                                : "Создать модель"
                        }}
                    </button>
                </form>

                <p
                    v-if="createError"
                    class="error"
                    role="alert"
                >
                    {{ createError }}
                </p>

                <div class="models-section">
                    <p v-if="trainingTotalsError" class="error" role="alert">
                        {{ trainingTotalsError }}
                    </p>
                    <div
                        v-if="modelsLoading"
                        class="state-message"
                    >
                        Загружаем модели...
                    </div>

                    <div
                        v-else-if="modelsError"
                        class="state-message"
                    >
                        <p class="error" role="alert">
                            {{ modelsError }}
                        </p>

                        <button
                            type="button"
                            class="secondary-button"
                            @click="loadModels"
                        >
                            Повторить
                        </button>
                    </div>

                    <div
                        v-else-if="models.length === 0"
                        class="empty-state"
                    >
                        <h2>Пока нет моделей</h2>

                        <p>
                            Создай первую модель с помощью формы выше.
                        </p>
                    </div>

                    <div
                        v-else
                        class="model-list"
                    >
                        <ModelCard
                            v-for="model in models"
                            :key="model.id"
                            :model="model"
                            :training-bytes="trainingTotals[model.id] ?? null"
                            :deleting="deletingModelID === model.id"
                            :disabled="deletingModelID !== null"
                            @delete="removeModel(model)"
                            @open="openModel(model)"
                        />
                    </div>
                </div>
            </div>
        </section>

        <p class="copyright">
            TEXTLAB © 2026
        </p>
    </main>
</template>
