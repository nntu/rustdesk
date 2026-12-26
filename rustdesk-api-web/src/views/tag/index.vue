<template>
  <div>
    <el-card class="list-query" shadow="hover">
      <el-form inline label-width="120px">
        <el-form-item v-if="isAdmin" :label="T('Owner')">
          <el-select v-model="listQuery.user_id" clearable @change="changeUser">
            <el-option
              v-for="item in allUsers"
              :key="item.id"
              :label="item.username"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="T('AddressBookName')">
          <el-select v-model="listQuery.collection_id" clearable>
            <el-option :value="0" :label="T('MyAddressBook')" />
            <el-option v-for="c in collectionListRes.list" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handlerQuery">{{ T('Filter') }}</el-button>
          <el-button type="danger" @click="toAdd">{{ T('Add') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>
    <el-card class="list-body" shadow="hover">
      <el-table :data="listRes.list" v-loading="listRes.loading" border>
        <el-table-column v-if="isAdmin" prop="id" label="ID" align="center" />
        <el-table-column v-if="isAdmin" :label="T('Owner')" align="center">
          <template #default="{ row }">
            <span v-if="row.user_id">
              <el-tag>{{ allUsers?.find((u) => u.id === row.user_id)?.username }}</el-tag>
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="collection_id" :label="T('AddressBookName')" align="center" width="190">
          <template #default="{ row }">
            <el-tag v-if="row.collection_id === 0" type="info" size="small">{{ T('PersonalBookBadge') }}</el-tag>
            <template v-else>
              <el-tag type="success" size="small">{{ T('SharedBookBadge') }}</el-tag>
              <span style="margin-left: 6px">{{ row.collection?.name }}</span>
            </template>
          </template>
        </el-table-column>
        <el-table-column prop="name" :label="T('Name')" align="center" />
        <el-table-column prop="color" :label="T('Color')" align="center">
          <template #default="{ row }">
            <div class="colors">
              <div style="background-color: var(--tag-bg-color)" class="colorbox">
                <div :style="{ backgroundColor: row.color }" class="dot" />
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" :label="T('CreatedAt')" align="center" />
        <el-table-column prop="updated_at" :label="T('UpdatedAt')" align="center" />
        <el-table-column :label="T('Actions')" align="center" width="250">
          <template #default="{ row }">
            <el-button @click="toEdit(row)">{{ T('Edit') }}</el-button>
            <el-button type="danger" @click="del(row)">{{ T('Delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    <el-card class="list-page" shadow="hover">
      <el-pagination
        background
        layout="prev, pager, next, sizes, jumper"
        :page-sizes="[10, 20, 50, 100]"
        v-model:page-size="listQuery.page_size"
        v-model:current-page="listQuery.page"
        :total="listRes.total"
      />
    </el-card>
    <el-dialog v-model="formVisible" :title="!formData.id ? T('Create') : T('Update')" width="800">
      <el-form class="dialog-form" ref="form" :model="formData" label-width="120px">
        <el-form-item v-if="isAdmin" :label="T('Owner')" prop="user_id" required>
          <el-select v-model="formData.user_id" @change="changeUserForUpdate">
            <el-option
              v-for="item in allUsers"
              :key="item.id"
              :label="item.username"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="T('AddressBookName')" prop="collection_id" required>
          <el-select v-model="formData.collection_id" clearable>
            <el-option :value="0" :label="T('MyAddressBook')" />
            <el-option v-for="c in collectionListResForUpdate.list" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="T('Name')" prop="name" required>
          <el-input v-model="formData.name" />
        </el-form-item>
        <el-form-item :label="T('Color')" prop="color" required>
          <el-color-picker v-model="formData.color" show-alpha @active-change="activeChange" />
          <div class="colors">
            <div style="background-color: var(--tag-bg-color)" class="colorbox">
              <div :style="{ backgroundColor: currentColor }" class="dot" />
            </div>
          </div>
        </el-form-item>
        <el-form-item>
          <el-button @click="formVisible = false">{{ T('Cancel') }}</el-button>
          <el-button @click="submit" type="primary">{{ T('Submit') }}</el-button>
        </el-form-item>
      </el-form>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onActivated, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useRepositories } from '@/views/tag/index'
import { T } from '@/utils/i18n'
import { loadAllUsers } from '@/global'

const props = defineProps({
  scope: { type: String, default: '' },
})
const route = useRoute()
const resolvedScope = computed(() => props.scope || route.meta?.scope || (route.path.startsWith('/my/') ? 'my' : 'admin'))
const isAdmin = computed(() => resolvedScope.value === 'admin')

const { allUsers, getAllUsers } = loadAllUsers()
if (isAdmin.value) {
  onMounted(getAllUsers)
}

const {
  listRes,
  listQuery,
  getList,
  handlerQuery,
  del,
  formVisible,
  formData,
  toEdit,
  toAdd,
  submit,
  activeChange,
  currentColor,
  collectionListRes,
  changeUser,
  collectionListResForUpdate,
  changeUserForUpdate,
} = useRepositories(resolvedScope.value)

onMounted(getList)
onActivated(getList)

watch(() => listQuery.page, getList)
watch(() => listQuery.page_size, handlerQuery)
</script>

<style scoped lang="scss">
.list-query .el-select {
  --el-select-width: 160px;
}

.colors {
  display: flex;
  justify-content: center;
  align-items: center;

  .colorbox {
    width: 50px;
    height: 30px;
    display: flex;
    justify-content: center;
    align-items: center;

    .dot {
      width: 10px;
      height: 10px;
      display: block;
      border-radius: 50%;
    }
  }
}
</style>
