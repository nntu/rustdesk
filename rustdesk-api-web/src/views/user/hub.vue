<template>
  <el-tabs v-model="activeTab" type="border-card" class="hub-tabs">
    <el-tab-pane :label="T('UserManage')" name="users" lazy>
      <UserList />
    </el-tab-pane>
    <el-tab-pane :label="T('GroupManage')" name="groups" lazy>
      <UserGroup />
    </el-tab-pane>
    <el-tab-pane :label="T('UserToken')" name="tokens" lazy>
      <UserToken />
    </el-tab-pane>
    <el-tab-pane :label="T('OauthManage')" name="oauth" lazy>
      <OauthManage />
    </el-tab-pane>
  </el-tabs>
</template>

<script setup>
import { ref } from 'vue';
import { T } from '@/utils/i18n';
import UserList from '@/views/user/index.vue';
import UserGroup from '@/views/group/index.vue';
import UserToken from '@/views/user/token.vue';
import OauthManage from '@/views/oauth/index.vue';

const activeTab = ref('users');
</script>

<style scoped>
.hub-tabs {
  border-radius: 10px;
}
</style>
