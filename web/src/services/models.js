import { apiRequest } from "./api.js";

// Получить список моделей.
export async function getModels() {
    const data = await apiRequest("/api/models");
    
    if (Array.isArray(data)) {
        return data;
    }
    
    if (Array.isArray(data?.models)) {
        return data.models;
    }
    
    throw new Error("Сервер вернул некорректный список моделей.");

}

export async function getAlgorithms() {
    const data = await apiRequest("/api/algorithms");

    if (Array.isArray(data)) {
        return data;
    }

    throw new Error("Сервер вернул некорректный список алгоритмов.");
}

// Создать модель.
export async function createModel(name, algorithmID) {
    const data = await apiRequest("/api/models", {
        method: "POST",
        body: JSON.stringify({
            name,
            algorithm_id: algorithmID,
        }),
    });
    
    return data?.model ?? data;
}

// Получить одну модель.
export async function getModel(modelID) {
    const data = await apiRequest(`/api/models/${modelID}`);
    
    return data?.model ?? data;
}

// Удалить модель.
export async function deleteModel(modelID) {
    return apiRequest(`/api/models/${modelID}`, {
        method: "DELETE",
    });
}

// Запустить обучение модели текстом.
export async function startTraining(modelID, text) {
    return apiRequest(`/api/models/${modelID}/train`, {
            method: "POST",
            body: JSON.stringify({
            text,
        }),
    });
}

// Запустить обучение модели из файла.
export async function startTrainingFromFile(modelID, file) {
    const formData = new FormData();
    
    // Название поля должно совпадать с именем поля на backend.
    formData.append("file", file);
    
    return apiRequest(`/api/models/${modelID}/train/file`, {
        method: "POST",
        body: formData,
    });
}

// Получить предсказание модели.
export async function getTrainingHistory(modelID) {
    const data = await apiRequest(`/api/models/${modelID}/trainings`);

    if (Array.isArray(data)) {
        return data;
    }

    throw new Error("Сервер вернул некорректную историю обучения.");
}

export async function getTrainingStatus(trainingID) {
    return apiRequest(`/api/trainings/${trainingID}`);
}

export async function getTrainingSummaries() {
    const data = await apiRequest("/api/training-summaries");

    if (Array.isArray(data)) {
        return data;
    }

    throw new Error("Сервер вернул некорректную сводку обучения.");
}

export async function predict(modelID, text) {
    const data = await apiRequest(`/api/models/${modelID}/predict`, {
        method: "POST",
            body: JSON.stringify({
            text,
        }),
    });
    
    if (typeof data?.prediction !== "string") {
        throw new Error("Сервер вернул некорректное предсказание.");
    }
    
    return data.prediction;
}
