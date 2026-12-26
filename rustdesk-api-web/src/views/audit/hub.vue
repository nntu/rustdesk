<template>
  <el-tabs v-model="activeTab" type="border-card" class="hub-tabs">
    <el-tab-pane :label="T('AuditConnLog')" name="conn" lazy>
      <ConnList />
    </el-tab-pane>
    <el-tab-pane :label="T('AuditFileLog')" name="file" lazy>
      <FileList />
    </el-tab-pane>
    <el-tab-pane label="Admin Audit" name="admin" lazy>
      <AdminList />
    </el-tab-pane>
  </el-tabs>
</template>

<script setup>
import { ref } from 'vue';
import { T } from '@/utils/i18n';
import ConnList from '@/views/audit/connList.vue';
import FileList from '@/views/audit/fileList.vue';
import AdminList from '@/views/audit/adminList.vue';

const activeTab = ref('conn');
</script>

<style scoped>
.hub-tabs {
  border-radius: 10px;
}
</style>
