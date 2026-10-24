<script setup>
import { ref } from "vue";
import { useRouter, RouterLink } from "vue-router";

import { authenticate } from "../services/auth.js";

const router = useRouter();

const login = ref("");
const password = ref("");

const loading = ref(false);
const error = ref("");

async function submit() {
    error.value = "";

    if (loading.value) {
        return;
    }

    if (!login.value.trim() || !password.value) {
        error.value = "Заполни все поля.";
        return;
    }

    loading.value = true;

    try {
        await authenticate(
            "register",
            login.value.trim(),
            password.value,
        );

        await router.replace({ name: "dashboard" });
    } catch (err) {
        error.value =
            err.message || "Не удалось создать аккаунт.";
    } finally {
        loading.value = false;
    }
}
</script>

<template>
    <main class="page">
        <section class="auth-card">
            <header class="header">
                <div class="logo">textlab</div>

                <p class="subtitle">
                    Текстовые модели. Твои правила.
                </p>
            </header>

            <h1>Регистрация</h1>

            <form class="form" @submit.prevent="submit">
                <div class="field">
                    <label for="login">Логин</label>

                    <input
                        id="login"
                        v-model="login"
                        type="text"
                        name="login"
                        placeholder="Придумай логин"
                        autocomplete="username"
                        required
                        :disabled="loading"
                    >
                </div>

                <div class="field">
                    <label for="password">Пароль</label>

                    <input
                        id="password"
                        v-model="password"
                        type="password"
                        name="password"
                        placeholder="Придумай пароль"
                        autocomplete="new-password"
                        required
                        :disabled="loading"
                    >
                </div>

                <p v-if="error" class="error" role="alert">
                    {{ error }}
                </p>

                <button
                    type="submit"
                    class="submit-button"
                    :disabled="loading"
                >
                    {{
                        loading
                            ? "Создаём аккаунт..."
                            : "Создать аккаунт"
                    }}
                </button>
            </form>

            <p class="footer">
                Уже есть аккаунт?

                <RouterLink
                    :to="{ name: 'login' }"
                    class="text-button"
                >
                    Войди
                </RouterLink>
            </p>
        </section>

        <p class="copyright">
            TEXTLAB © 2026
        </p>
    </main>
</template>
