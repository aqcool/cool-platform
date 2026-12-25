import { createRouter, createWebHistory } from 'vue-router';
import HomeView from '@/views/HomeView.vue';
import ProductDetailView from '@/views/ProductDetailView.vue';
import SolutionsView from '@/views/SolutionsView.vue';
import ResourcesView from '@/views/ResourcesView.vue';
import DocsView from '@/views/DocsView.vue';
import ContactView from '@/views/ContactView.vue';

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
      meta: { title: '武汉灵创引擎网络科技有限公司 · LingChuang Engine' },
    },
    {
      path: '/products/:slug',
      name: 'product-detail',
      component: ProductDetailView,
      meta: { title: '产品介绍 · 武汉灵创引擎' },
    },
    {
      path: '/solutions',
      name: 'solutions',
      component: SolutionsView,
      meta: { title: '解决方案 · 武汉灵创引擎' },
    },
    {
      path: '/resources',
      name: 'resources',
      component: ResourcesView,
      meta: { title: '资源中心 · 武汉灵创引擎' },
    },
    {
      path: '/docs/:slug?',
      name: 'docs',
      component: DocsView,
      meta: { title: '开发者文档 · 武汉灵创引擎' },
    },
    {
      path: '/contact',
      name: 'contact',
      component: ContactView,
      meta: { title: '联系我们 · 武汉灵创引擎' },
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/',
    },
  ],
  scrollBehavior(to) {
    if (to.hash) {
      return { el: to.hash, behavior: 'smooth' };
    }
    return { top: 0 };
  },
});

router.afterEach((to) => {
  if (typeof to.meta?.title === 'string') {
    document.title = to.meta.title;
  }
});

export default router;
