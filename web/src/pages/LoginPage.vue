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
            "login",
            login.value.trim(),
            password.value,
        );

        await router.replace({ name: "dashboard" });
    } catch (err) {
        error.value =
            err.message || "Не удалось выполнить вход.";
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

            <h1>Вход</h1>

            <form class="form" @submit.prevent="submit">
                <div class="field">
                    <label for="login">Логин</label>

                    <input
                        id="login"
                        v-model="login"
                        type="text"
                        name="login"
                        placeholder="Твой логин"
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
                        placeholder="Твой пароль"
                        autocomplete="current-password"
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
                    {{ loading ? "Входим..." : "Войти" }}
                </button>
            </form>

            <p class="footer">
                Нет аккаунта?

                <RouterLink
                    :to="{ name: 'register' }"
                    class="text-button"
                >
                    Зарегистрируйся
                </RouterLink>
            </p>
        </section>

        <p class="copyright">
            TEXTLAB © 2026
        </p>
    </main>
</template>
