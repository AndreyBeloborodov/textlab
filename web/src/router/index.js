import { createRouter, createWebHistory } from "vue-router";

import LoginPage from "../pages/LoginPage.vue";
import RegisterPage from "../pages/RegisterPage.vue";
import DashboardPage from "../pages/DashboardPage.vue";
import ModelPage from "../pages/ModelPage.vue";

import { getAccessToken } from "../services/auth.js";

const routes = [
    {
        path: "/",
        redirect: "/dashboard",
    },
    {
        path: "/login",
        name: "login",
        component: LoginPage,
        meta: {
            guestOnly: true,
        },
    },
    {
        path: "/register",
        name: "register",
        component: RegisterPage,
        meta: {
            guestOnly: true,
        },
    },
    {
        path: "/dashboard",
        name: "dashboard",
        component: DashboardPage,
        meta: {
            requiresAuth: true,
        },
    },
    {
        path: "/models/:id",
        name: "model",
        component: ModelPage,
        meta: {
            requiresAuth: true,
        },
    },
];

const router = createRouter({
    history: createWebHistory(),
    routes,
});

router.beforeEach(async (to) => {
    // Проверяем сессию только на страницах,
    // доступ к которым зависит от авторизации.
    if (!to.meta.requiresAuth && !to.meta.guestOnly) {
        return true;
    }

    let isLoggedIn = false;

    try {
        await getAccessToken();
        isLoggedIn = true;
    } catch {
        isLoggedIn = false;
    }

    if (to.meta.requiresAuth && !isLoggedIn) {
        return { name: "login" };
    }

    if (to.meta.guestOnly && isLoggedIn) {
        return { name: "dashboard" };
    }

    return true;
});

export default router;
