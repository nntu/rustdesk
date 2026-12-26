<template>
  <el-menu
    class="menus"
    :collapse="isCollapse"
    :default-active="activeIndex"
    router
  >
    <template v-for="section in sections" :key="section.name">
      <div v-if="!isCollapse && section.meta?.title" class="menu-section-title">
        {{ T(section.meta.title) }}
      </div>
      <menu-item
        v-for="child in visibleChildren(section)"
        :key="child.name"
        :route="child"
      />
    </template>
  </el-menu>
</template>

<script>
import { computed, defineComponent } from 'vue';
import { useRoute } from 'vue-router';
import { useRouteStore } from '@/store/router';
import { useAppStore } from '@/store/app';
import { T } from '@/utils/i18n';
import MenuItem from '@/layout/components/menu/item.vue';

export default defineComponent({
  name: 'Menu',
  components: { MenuItem },
  setup() {
    const route = useRoute();
    const app = useAppStore();
    const routeStore = useRouteStore();

    const isCollapse = computed(() => app.setting.sideIsCollapse);
    const activeIndex = computed(() => route.name);
    const sections = computed(() =>
      (routeStore.routes || []).filter((r) => visibleChildren(r).length > 0),
    );

    const visibleChildren = (section) =>
      (section.children || []).filter((c) => !c.meta?.hide);

    return {
      sections,
      visibleChildren,
      activeIndex,
      isCollapse,
      T,
    };
  },
});
</script>

<style lang="scss" scoped>
.menus {
  min-height: 100dvh;
  border-right: none;
  padding: 10px 8px 24px;

  &:not(.el-menu--collapse) {
    width: var(--sideBarWidth);
  }
}

.menu-section-title {
  padding: 12px 12px 4px;
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--el-text-color-secondary);

  &:first-child {
    padding-top: 4px;
  }
}

:deep(.el-menu-item),
:deep(.el-sub-menu__title) {
  height: 38px;
  line-height: 38px;
  border-radius: 8px;
  margin: 2px 0;
  font-weight: 500;
}

:deep(.el-menu-item.is-active) {
  background: #eff6ff;
  font-weight: 600;
  box-shadow: inset 3px 0 0 var(--primaryColor);
}

:deep(.el-icon) {
  font-size: 17px;
}
</style>
