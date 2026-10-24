import {
    getAccessToken,
    clearAccessToken,
} from "./auth.js";

import { httpRequest } from "./http.js";

// Выполняет авторизованный API-запрос.
export async function apiRequest(path, options = {}) {
    const { auth = true, ...fetchOptions } = options;

    // Для открытых endpoints токен не требуется.
    if (!auth) {
        return httpRequest(path, fetchOptions);
    }

    // Получаем действующий access token.
    let token = await getAccessToken();

    try {
        return await sendAuthorizedRequest(path, fetchOptions, token);
    } catch (error) {
        // Повторяем запрос только при 401.
        if (error.status !== 401) {
            throw error;
        }

        // Удаляем недействительный токен.
        clearAccessToken();

        // Получаем новый токен через refresh cookie.
        token = await getAccessToken();

        // Повторяем исходный запрос один раз.
        return sendAuthorizedRequest(path, fetchOptions, token);
    }
}

// Выполняет запрос с заданным access token.
async function sendAuthorizedRequest(path, options, token) {
    try {
        return await httpRequest(path, {
            ...options,
            headers: {
                ...Object.fromEntries(
                    new Headers(options.headers || {}).entries(),
                ),
                Authorization: `Bearer ${token}`,
            },
        });
    } catch (error) {
        // Добавляем HTTP-статус, чтобы apiRequest мог определить 401.
        throw error;
    }
}
