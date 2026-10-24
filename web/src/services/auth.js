import { httpRequest } from "./http.js";

// Access token хранится только в памяти приложения.
let accessToken = null;
let accessTokenExpiresAt = null;

// Promise текущего обновления токена.
let refreshPromise = null;

// Promise текущего выхода.
let logoutPromise = null;

// Promise текущего входа или регистрации.
let authenticatePromise = null;

// Обновляем токен заранее, если до истечения осталось меньше 30 секунд.
const TOKEN_REFRESH_MARGIN_MS = 30_000;

// Проверяет, можно ли использовать access token.
function isAccessTokenUsable() {
    return (
        accessToken !== null &&
        accessTokenExpiresAt !== null &&
        accessTokenExpiresAt > Date.now() + TOKEN_REFRESH_MARGIN_MS
    );
}

// Сохраняет access token в памяти.
function saveAccessToken(token, expiresAt) {
    if (
        typeof token !== "string" ||
        typeof expiresAt !== "number" ||
        !Number.isFinite(expiresAt)
    ) {
        throw new Error("Сервер вернул некорректный access token.");
    }

    accessToken = token;
    accessTokenExpiresAt = expiresAt;
}

// Удаляет access token из памяти.
export function clearAccessToken() {
    accessToken = null;
    accessTokenExpiresAt = null;
}

// Выполняет вход или регистрацию.
export async function authenticate(mode, login, password) {
    if (authenticatePromise) {
        await authenticatePromise;
    }

    if (logoutPromise) {
        await logoutPromise;
    }

    // Дожидаемся завершения обновления старой сессии.
    if (refreshPromise) {
        try {
            await refreshPromise;
        } catch {
            // Старый токен не нужен для нового входа.
        }
    }

    clearAccessToken();

    const endpoint = mode === "register"
        ? "/api/auth/register"
        : "/api/auth/login";

    const operation = (async () => {
        const data = await httpRequest(endpoint, {
            method: "POST",
            body: JSON.stringify({ login, password }),
        });

        if (!data?.access_token || !data?.user) {
            throw new Error("Сервер вернул неожиданный ответ.");
        }

        saveAccessToken(data.access_token, data.expires_at);

        return data.user;
    })();

    authenticatePromise = operation;

    try {
        return await operation;
    } finally {
        if (authenticatePromise === operation) {
            authenticatePromise = null;
        }
    }
}

// Обновляет access token с помощью refresh cookie.
async function refreshAccessToken() {
    try {
        const data = await httpRequest("/api/auth/refresh", {
            method: "POST",
        });

        if (typeof data?.access_token !== "string") {
            throw new Error("Сервер не вернул access token.");
        }

        saveAccessToken(data.access_token, data.expires_at);

        return accessToken;
    } catch (error) {
        clearAccessToken();
        throw error;
    }
}

// Возвращает действующий access token.
export async function getAccessToken() {
    if (logoutPromise) {
        throw new Error("Сессия завершается.");
    }

    if (authenticatePromise) {
        await authenticatePromise;

        if (isAccessTokenUsable()) {
            return accessToken;
        }
    }

    if (isAccessTokenUsable()) {
        return accessToken;
    }

    // Используем уже выполняющееся обновление, если оно есть.
    if (refreshPromise) {
        return refreshPromise;
    }

    const operation = refreshAccessToken();
    refreshPromise = operation;

    try {
        return await operation;
    } finally {
        if (refreshPromise === operation) {
            refreshPromise = null;
        }
    }
}

// Отправляет запрос выхода.
export async function logoutRequest() {
    return httpRequest("/api/auth/logout", {
        method: "POST",
    });
}

// Завершает сессию.
export function logout() {
    if (logoutPromise) {
        return logoutPromise;
    }

    const operation = Promise.resolve().then(async () => {
        try {
            // Дожидаемся уже начавшегося обновления токена.
            if (refreshPromise) {
                try {
                    await refreshPromise;
                } catch {
                    // Продолжаем выход, даже если обновление не удалось.
                }
            }

            clearAccessToken();

            // Сервер отзывает refresh token и очищает cookie.
            await logoutRequest();
        } catch (error) {
            console.error("Ошибка выхода:", error);
        } finally {
            clearAccessToken();
        }
    });

    logoutPromise = operation;

    return operation.finally(() => {
        if (logoutPromise === operation) {
            logoutPromise = null;
        }
    });
}
