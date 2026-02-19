import {
  createRouter,
  createWebHistory,
} from "vue-router";
import Home from "./Home.vue";
import CreateQuestion from "./CreateQuestion.vue";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/",
      component: Home,
    },
    {
      path: "/create",
      component: CreateQuestion,
    },
  ],
});

export default router;
