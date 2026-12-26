<template>
  <div>
    <el-card class="list-query" shadow="hover">
      <el-form inline label-width="80px">
        <el-form-item label="Action">
          <el-input v-model="query.action" clearable placeholder="peer.kick, server.send_cmd..." />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleFilter">{{ T('Filter') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>
    <el-card class="list-body" shadow="hover">
      <el-table :data="listRes.list" v-loading="listRes.loading" border>
        <el-table-column prop="id" label="ID" align="center" width="80" />
        <el-table-column prop="actor_name" :label="T('User')" align="center" width="130" />
        <el-table-column prop="actor_ip" label="IP" align="center" width="140" />
        <el-table-column prop="action" label="Action" align="center" width="150">
          <template #default="{ row }">
            <el-tag size="small">{{ row.action }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="target_type" label="Target Type" align="center" width="120" />
        <el-table-column prop="target_id" label="Target ID" align="center" width="160" />
        <el-table-column prop="details" label="Details" align="center" show-overflow-tooltip />
        <el-table-column prop="created_at" :label="T('CreatedAt')" align="center" width="180" />
      </el-table>
    </el-card>
    <el-card class="list-page" shadow="hover">
      <el-pagination
        background
        layout="prev, pager, next, sizes, jumper"
        :page-sizes="[10, 20, 50, 100]"
        v-model:page-size="query.page_size"
        v-model:current-page="query.page"
        :total="listRes.total"
      />
    </el-card>
  </div>
</template>

<script setup>
import { onActivated, onMounted, reactive, watch } from 'vue'
import { adminAuditList } from '@/api/audit'
import { T } from '@/utils/i18n'

const query = reactive({
  page: 1,
  page_size: 20,
  action: '',
})

const listRes = reactive({
  list: [],
  total: 0,
  loading: false,
})

async function getList() {
  listRes.loading = true
  try {
    const res = await adminAuditList(query)
    if (!res.code) {
      listRes.list = res.data.list || []
      listRes.total = res.data.total || 0
    }
  } finally {
    listRes.loading = false
  }
}

function handleFilter() {
  query.page = 1
  getList()
}

onMounted(getList)
onActivated(getList)
watch(() => query.page, getList)
watch(() => query.page_size, handleFilter)
</script>
