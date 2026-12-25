<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";

import AppHeader from "../components/AppHeader.vue";

import { logout } from "../services/auth.js";

import {
    getModel,
    getTrainingHistory,
    startTraining as startTrainingRequest,
    startTrainingFromFile as startTrainingFromFileRequest,
    predict as predictRequest,
} from "../services/models.js";

const route = useRoute();
const router = useRouter();

const model = ref(null);
const modelLoading = ref(true);
const modelError = ref("");

const trainingText = ref("");
const trainingLoading = ref(false);
const trainingError = ref("");
const trainingResult = ref(null);

const trainingHistory = ref([]);
const historyLoading = ref(false);
const historyError = ref("");
const totalTrainingBytes = computed(() =>
    trainingHistory.value.reduce(
        (total, item) => total + Number(item.input_bytes || 0),
        0,
    ),
);

// Состояние обучения из файла.
const trainingFile = ref(null);
const fileInput = ref(null);
const fileTrainingLoading = ref(false);
const fileTrainingError = ref("");
const fileTrainingResult = ref(null);

const predictionText = ref("");
const prediction = ref("");
const predictionLoading = ref(false);
const predictionError = ref("");

const loggingOut = ref(false);

let predictionTimer = null;
let predictionRequestID = 0;

const modelID = route.params.id;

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

async function loadModel() {
    modelLoading.value = true;
    modelError.value = "";

    try {
        model.value = await getModel(modelID);
    } catch (err) {
        modelError.value =
            err.message || "Не удалось загрузить модель.";
    } finally {
        modelLoading.value = false;
    }
}

async function loadTrainingHistory() {
    historyLoading.value = true;
    historyError.value = "";

    try {
        trainingHistory.value = await getTrainingHistory(modelID);
    } catch (err) {
        historyError.value =
            err.message || "Не удалось загрузить историю обучения.";
    } finally {
        historyLoading.value = false;
    }
}

function formatTrainingDate(value) {
    return new Intl.DateTimeFormat("ru-RU", {
        dateStyle: "short",
        timeStyle: "short",
    }).format(new Date(value));
}

function formatTrainingSize(bytes) {
    if (bytes == null) {
        return "—";
    }
    if (bytes < 1024 * 1024) {
        return `${(bytes / 1024).toFixed(1)} КБ`;
    }
    return `${(bytes / (1024 * 1024)).toFixed(2)} МиБ`;
}

async function startTraining() {
    trainingError.value = "";
    trainingResult.value = null;

    if (!trainingText.value.trim()) {
        trainingError.value = "Введи текст для обучения.";
        return;
    }

    if (trainingLoading.value) {
        return;
    }

    trainingLoading.value = true;

    try {
        trainingResult.value = await startTrainingRequest(
            modelID,
            trainingText.value,
        );
    } catch (err) {
        trainingError.value =
            err.message || "Не удалось запустить обучение.";
    } finally {
        trainingLoading.value = false;
    }
}

// Обрабатывает выбор файла.
function handleFileChange(event) {
    const file = event.target.files?.[0] ?? null;

    trainingFile.value = file;
    fileTrainingError.value = "";
    fileTrainingResult.value = null;

    if (!file) {
        return;
    }

    // Разрешаем только TXT.
    if (!file.name.toLowerCase().endsWith(".txt")) {
        fileTrainingError.value = "Выбери файл с расширением .txt.";
        trainingFile.value = null;
        event.target.value = "";
        return;
    }

    // Ограничиваем размер файла 10 MiB.
    const maxFileSize = 10 * 1024 * 1024;

    if (file.size > maxFileSize) {
        fileTrainingError.value = "Размер файла не должен превышать 10 МБ.";
        trainingFile.value = null;
        event.target.value = "";
    }
}

// Очищает выбранный файл.
function clearTrainingFile() {
    trainingFile.value = null;
    fileTrainingError.value = "";
    fileTrainingResult.value = null;

    if (fileInput.value) {
        fileInput.value.value = "";
    }
}

// Запускает обучение из файла.
async function startTrainingFromFile() {
    fileTrainingError.value = "";
    fileTrainingResult.value = null;

    if (!trainingFile.value) {
        fileTrainingError.value = "Сначала выбери TXT-файл.";
        return;
    }

    if (fileTrainingLoading.value) {
        return;
    }

    fileTrainingLoading.value = true;

    try {
        fileTrainingResult.value = await startTrainingFromFileRequest(
            modelID,
            trainingFile.value,
        );
    } catch (err) {
        fileTrainingError.value =
            err.message || "Не удалось запустить обучение из файла.";
    } finally {
        fileTrainingLoading.value = false;
    }
}

async function requestPrediction(text, requestID) {
    predictionLoading.value = true;
    predictionError.value = "";

    try {
        const result = await predictRequest(modelID, text);

        // Не показываем результат устаревшего запроса.
        if (requestID !== predictionRequestID) {
            return;
        }

        prediction.value = result;
    } catch (err) {
        if (requestID !== predictionRequestID) {
            return;
        }

        prediction.value = "";

        predictionError.value =
            err.message || "Не удалось предсказать продолжение.";
    } finally {
        if (requestID === predictionRequestID) {
            predictionLoading.value = false;
        }
    }
}

watch(predictionText, (text) => {
    clearTimeout(predictionTimer);

    // Инвалидируем предыдущий запрос, чтобы его ответ
    // не перезаписал результат для нового текста.
    const requestID = ++predictionRequestID;

    prediction.value = "";
    predictionError.value = "";

    if (!text.trim()) {
        predictionLoading.value = false;
        return;
    }

    predictionTimer = setTimeout(() => {
        requestPrediction(text, requestID);
    }, 400);
});

function goToDashboard() {
    router.push({ name: "dashboard" });
}

onMounted(() => {
    loadModel();
    loadTrainingHistory();
});

onUnmounted(() => {
    clearTimeout(predictionTimer);

    // Игнорируем результаты запросов после ухода со страницы.
    predictionRequestID++;
});
</script>

<template>
    <main class="page">
        <section class="cabinet-card">
            <AppHeader
                subtitle="Модель"
                :logging-out="loggingOut"
                @logout="handleLogout"
            />

            <div class="cabinet-content">
                <button
                    type="button"
                    class="secondary-button back-button"
                    @click="goToDashboard"
                >
                    ← Мои модели
                </button>

                <div v-if="modelLoading" class="state-message">
                    Загружаем модель...
                </div>

                <div v-else-if="modelError" class="state-message">
                    <p class="error" role="alert">
                        {{ modelError }}
                    </p>

                    <button
                        type="button"
                        class="secondary-button"
                        @click="loadModel"
                    >
                        Повторить
                    </button>
                </div>

                <template v-else-if="model">
                    <header class="model-hero">
                        <div class="model-hero-content">
                            <h1>{{ model.name }}</h1>

                            <div class="model-metadata">

                                <p class="section-description">
                                    ID: {{ model.id }}
                                </p>
                                <p class="section-description">
                                    Алгоритм: {{ model.algorithm_id }}
                                </p>
                                <p class="section-description">
                                    Общий объём обучающих данных:
                                    {{ historyLoading ? "Загружаем..." : formatTrainingSize(historyError ? null : totalTrainingBytes) }}
                                </p>
                                </div>
                        </div>
                    </header>

                    <div class="model-workspaces">
                        <section class="workspace-section training-workspace">
                            <h2>Обучение</h2>

                            <p class="section-description">
                                Введи текст, на котором будет обучена модель.
                            </p>


                            <div class="training-methods">
                                <div class="file-training">
                                    <h3>Обучение из файла</h3>

                                    <p class="section-description">
                                        Выбери текстовый файл UTF-8 в формате TXT размером до 10 МБ.
                                    </p>

                                    <div class="file-controls">
                                        <input
                                            ref="fileInput"
                                            class="file-input"
                                            type="file"
                                            accept=".txt,text/plain"
                                            :disabled="fileTrainingLoading"
                                            @change="handleFileChange"
                                        />

                                        <div v-if="trainingFile" class="file-info">
                                            <span class="file-name">
                                                {{ trainingFile.name }}
                                            </span>

                                            <span class="file-size">
                                                {{ (trainingFile.size / 1024).toFixed(1) }} КБ
                                            </span>

                                            <button
                                                type="button"
                                                class="secondary-button"
                                                :disabled="fileTrainingLoading"
                                                @click="clearTrainingFile"
                                            >
                                                Убрать
                                            </button>
                                        </div>
                                    </div>

                                    <p
                                        v-if="fileTrainingError"
                                        class="error"
                                        role="alert"
                                    >
                                        {{ fileTrainingError }}
                                    </p>

                                    <button
                                        type="button"
                                        class="submit-button"
                                        :disabled="!trainingFile || fileTrainingLoading"
                                        @click="startTrainingFromFile"
                                    >
                                        {{
                                            fileTrainingLoading
                                                ? "Загружаем файл..."
                                                : "Обучить из файла"
                                        }}
                                    </button>

                                    <div
                                        v-if="fileTrainingResult"
                                        class="result-panel"
                                        role="status"
                                    >
                                        <h3>Обучение отправлено</h3>

                                        <p>
                                            Сервер принял задачу на обучение из файла.
                                        </p>

                                        <pre class="result-json">{{ JSON.stringify(fileTrainingResult, null, 2) }}</pre>
                                    </div>
                                </div>

                                <div class="manual-training">
                                    <div class="training-divider">
                                        <span>или введи текст вручную</span>
                                    </div>

                                    <form
                                        class="workspace-form"
                                        @submit.prevent="startTraining"
                                    >
                                        <textarea
                                            v-model="trainingText"
                                            class="text-area"
                                            placeholder="Вставь обучающий текст..."
                                            rows="8"
                                            required
                                            :disabled="trainingLoading"
                                        ></textarea>

                                        <p
                                            v-if="trainingError"
                                            class="error"
                                            role="alert"
                                        >
                                            {{ trainingError }}
                                        </p>

                                        <button
                                            type="submit"
                                            class="submit-button"
                                            :disabled="trainingLoading"
                                        >
                                            {{
                                                trainingLoading
                                                    ? "Запускаем обучение..."
                                                    : "Начать обучение"
                                            }}
                                        </button>
                                    </form>

                                    <div
                                        v-if="trainingResult"
                                        class="result-panel"
                                        role="status"
                                    >
                                        <h3>Обучение отправлено</h3>

                                        <p>
                                            Сервер принял задачу. Ниже — информация,
                                            возвращённая API:
                                        </p>

                                        <pre class="result-json">{{ JSON.stringify(trainingResult, null, 2) }}</pre>
                                    </div>
                                    </div>
                                </div>
                        </section>

                        <section class="workspace-section history-workspace">
                            <div class="section-heading">
                                <h2>История обучения</h2>
                                <button
                                    type="button"
                                    class="secondary-button"
                                    :disabled="historyLoading"
                                    @click="loadTrainingHistory"
                                >
                                    {{ historyLoading ? "Обновляем..." : "Обновить" }}
                                </button>
                            </div>

                            <p v-if="historyError" class="error" role="alert">
                                {{ historyError }}
                            </p>
                            <p v-else-if="historyLoading" class="state-message">
                                Загружаем историю...
                            </p>
                            <p v-else-if="trainingHistory.length === 0" class="section-description">
                                Успешных обучений пока нет.
                            </p>
                            <div v-else class="model-list">
                                <article
                                    v-for="item in trainingHistory"
                                    :key="item.id"
                                    class="model-card"
                                >
                                    <div class="model-info">
                                        <h3>Обучение #{{ item.id }}</h3>
                                        <p class="model-id">
                                            Завершено: {{ formatTrainingDate(item.completed_at) }}
                                        </p>
                                        <p class="model-id">
                                            Данные: {{ formatTrainingSize(item.input_bytes) }}
                                        </p>
                                    </div>
                                </article>
                            </div>
                        </section>

                        <section class="workspace-section prediction-workspace">
                            <h2>Предсказание</h2>

                            <p class="section-description">
                                Начни вводить текст. Продолжение появится серым
                                цветом.
                            </p>

                            <div class="prediction-editor">
                                <div
                                    class="prediction-overlay"
                                    aria-hidden="true"
                                >
                                    <span class="prediction-input">{{ predictionText }}</span>
                                    <span class="prediction-suggestion">{{ prediction }}</span>
                                </div>

                                <textarea
                                    v-model="predictionText"
                                    class="prediction-input-area"
                                    placeholder="Начни писать..."
                                    rows="6"
                                    spellcheck="false"
                                    aria-label="Текст для предсказания"
                                ></textarea>
                            </div>

                            <p
                                v-if="predictionLoading"
                                class="section-description"
                            >
                                Предсказываем продолжение...
                            </p>

                            <p
                                v-if="predictionError"
                                class="error"
                                role="status"
                            >
                                {{ predictionError }}
                            </p>

                            <p class="prediction-hint">
                                Серый текст — предположение модели, а не часть
                                введённого текста.
                            </p>
                        </section>
                        </div>
                </template>
            </div>
        </section>

        <p class="copyright">
            TEXTLAB © 2026
        </p>
    </main>
</template>
