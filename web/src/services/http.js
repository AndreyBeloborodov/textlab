// Отправляет HTTP-запрос и возвращает разобранный ответ.
export async function httpRequest(path, options = {}) {
    const headers = new Headers(options.headers || {});
    const isFormData = options.body instanceof FormData;
    
    if (options.body && !isFormData && !headers.has("Content-Type")) {
        headers.set("Content-Type", "application/json");
    }
    
    // Для FormData браузер самостоятельно задаст multipart/form-data
    // с необходимым boundary.
    if (isFormData) {
        headers.delete("Content-Type");
    }
    
    const response = await fetch(path, {
        ...options,
        headers,
        credentials: "same-origin",
    });
    
    const text = await response.text();
    
    let data = null;
    
    if (text) {
        try {
            data = JSON.parse(text);
        } catch {
            data = { message: text };
        }
    }
    
    if (!response.ok) {
        const error = new Error(
            data?.error ||
            data?.message ||
            `Ошибка HTTP: ${response.status}`,
        );
    
        error.status = response.status;
    
        throw error;
    }
    
    return data;
}
