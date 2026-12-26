<template>
  <el-tabs v-model="activeTab" type="border-card" class="hub-tabs">
    <el-tab-pane :label="T('AddressBookManage')" name="books" lazy>
      <AddressBookList />
    </el-tab-pane>
    <el-tab-pane :label="T('AddressBookNameManage')" name="collections" lazy>
      <AddressBookCollection scope="admin" />
    </el-tab-pane>
    <el-tab-pane :label="T('TagsManage')" name="tags" lazy>
      <TagList scope="admin" />
    </el-tab-pane>
    <el-tab-pane :label="T('ShareRecord')" name="shares" lazy>
      <ShareRecordList scope="admin" />
    </el-tab-pane>
  </el-tabs>
</template>

<script setup>
import { ref } from 'vue';
import { T } from '@/utils/i18n';
import AddressBookList from '@/views/address_book/index.vue';
import AddressBookCollection from '@/views/address_book/collection.vue';
import TagList from '@/views/tag/index.vue';
import ShareRecordList from '@/views/share_record/index.vue';

const activeTab = ref('books');
</script>

<style scoped>
.hub-tabs {
  border-radius: 10px;
}
</style>
