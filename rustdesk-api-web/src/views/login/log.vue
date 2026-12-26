<template>
  <div>
    <el-card class="list-query" shadow="hover">
      <el-form inline label-width="80px">
        <el-form-item v-if="isAdmin" :label="T('User')">
          <el-select v-model="listQuery.user_id" clearable>
            <el-option
              v-for="item in allUsers"
              :key="item.id"
              :label="item.username"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handlerQuery">{{ T('Filter') }}</el-button>
          <el-button type="danger" @click="toBatchDelete">{{ T('BatchDelete') }}</el-button>
          <el-button v-if="isAdmin" type="success" @click="toExport">{{ T('Export') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>
    <el-card class="list-body" shadow="hover">
      <el-table :data="listRes.list" v-loading="listRes.loading" border @selection-change="handleSelectionChange">
        <el-table-column type="selection" align="center" width="44" />
        <el-table-column v-if="isAdmin" :label="T('Owner')" align="center" width="110">
          <template #default="{ row }">
            <span v-if="row.user_id">
              <el-tag size="small">{{ allUsers?.find((u) => u.id === row.user_id)?.username }}</el-tag>
            </span>
          </template>
        </el-table-column>
        <el-table-column :label="`Client / ${T('Peer')}`" min-width="175" show-overflow-tooltip>
          <template #default="{ row }">
            <div style="display:flex;flex-direction:column;gap:2px;line-height:1.3;">
              <span style="font-weight:500;">{{ row.client || '—' }} · {{ row.device_id || row.peer?.id || '—' }}</span>
              <span style="font-size:12px;color:var(--el-text-color-secondary);">{{ row.platform || row.type || '—' }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="IP / UUID" min-width="170" show-overflow-tooltip>
          <template #default="{ row }">
            <div style="display:flex;flex-direction:column;gap:2px;line-height:1.3;">
              <span>{{ row.ip || '—' }}</span>
              <span style="font-size:12px;color:var(--el-text-color-secondary);">{{ row.uuid || '—' }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" :label="T('CreatedAt')" min-width="155" />
        <el-table-column :label="T('Actions')" align="center" width="165">
          <template #default="{ row }">
            <el-button size="small" @click="showDetail(row)">{{ T('Details') || 'Chi tiết' }}</el-button>
            <el-button size="small" type="danger" @click="del(row)">{{ T('Delete') }}</el-button>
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
  </div>
</template>

<script setup>
import { computed, onActivated, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { loadAllUsers } from '@/global'
import { useRepositories } from '@/views/login/log.js'
import { T } from '@/utils/i18n'
import { showDetailModal } from '@/utils/peerDetailModal'

const showDetail = (row) => {
  showDetailModal({
    title: `${T('LoginLog')} #${row.id}`,
    fields: [
      ['ID', row.id],
      [T('Owner'), allUsers.value?.find((u) => u.id === row.user_id)?.username || '—'],
      ['Client', row.client || '—'],
      [T('Peer'), row.device_id || row.peer?.id || '—'],
      ['IP', row.ip || '—'],
      ['Type', row.type || '—'],
      ['Platform/UA', row.platform || '—'],
      ['UUID', row.uuid || '—'],
      [T('CreatedAt'), row.created_at || '—'],
    ],
  })
}

const props = defineProps({
  scope: { type: String, default: '' },
})
const route = useRoute()
const resolvedScope = computed(() => props.scope || route.meta?.scope || (route.path.startsWith('/my/') ? 'my' : 'admin'))
const isAdmin = computed(() => resolvedScope.value === 'admin')

const { allUsers, getAllUsers } = loadAllUsers()
if (isAdmin.value) {
  getAllUsers()
}

const {
  listRes,
  listQuery,
  getList,
  handlerQuery,
  del,
  batchdel,
  toExport,
} = useRepositories(resolvedScope.value)

onMounted(getList)
onActivated(getList)

watch(() => listQuery.page, getList)
watch(() => listQuery.page_size, handlerQuery)

const multipleSelection = ref([])
const handleSelectionChange = (val) => {
  multipleSelection.value = val
}
const toBatchDelete = () => {
  if (multipleSelection.value.length === 0) {
    return
  }
  batchdel(multipleSelection.value)
}
</script>

<style scoped lang="scss">
.list-query .el-select {
  --el-select-width: 160px;
}
</style>
