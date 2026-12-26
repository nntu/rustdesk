<template>
  <div>
    <el-card class="list-query" shadow="hover">
      <el-form inline label-width="80px">
        <el-form-item :label="T('Peer')">
          <el-input v-model="listQuery.peer_id" clearable></el-input>
        </el-form-item>
        <el-form-item :label="T('FromPeer')">
          <el-input v-model="listQuery.from_peer" clearable></el-input>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handlerQuery">{{ T('Filter') }}</el-button>
          <el-button type="danger" @click="toBatchDelete">{{ T('BatchDelete') }}</el-button>
          <el-button type="success" @click="toExport">{{ T('Export') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>
    <el-card class="list-body" shadow="hover">
      <el-table :data="listRes.list" v-loading="listRes.loading" border @selection-change="handleSelectionChange">
        <el-table-column type="selection" align="center" width="44"/>
        <el-table-column prop="id" label="ID" align="center" width="75"/>
        <el-table-column :label="`${T('FromPeer')} → ${T('Peer')}`" min-width="230">
          <template #default="{row}">
            <div style="display:flex;flex-direction:column;gap:2px;line-height:1.3;">
              <span style="font-weight:500;">
                {{ row.from_hostname || row.from_name || row.from_peer || row.from_inferred_peer_id || row.ip || '—' }}
                <el-tag v-if="row.from_inferred" size="small" type="info" style="margin:0 4px;">~IP</el-tag>
                → {{ row.peer_hostname || row.peer_id }}
              </span>
              <span style="font-size:12px;color:var(--el-text-color-secondary);">
                {{ row.from_peer || row.from_inferred_peer_id || '—' }} ({{ row.from_username || '—' }})
                → {{ row.peer_id }} ({{ row.peer_username || '—' }})
              </span>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="`${T('Ip')} / ${T('Type')}`" min-width="150">
          <template #default="{row}">
            <div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap;">
              <span>{{ row.ip || '—' }}</span>
              <el-tag v-if="row.type === 1" type="warning" size="small">{{ T('File') }}</el-tag>
              <el-tag v-else size="small">{{ T('Common') }}</el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" :label="T('CreatedAt')" min-width="155"/>
        <el-table-column :label="T('Actions')" align="center" width="165">
          <template #default="{row}">
            <el-button size="small" @click="showDetail(row)">{{ T('Details') || 'Chi tiết' }}</el-button>
            <el-button size="small" type="danger" @click="del(row)">{{ T('Delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    <el-card class="list-page" shadow="hover">
      <el-pagination background
                     layout="prev, pager, next, sizes, jumper"
                     :page-sizes="[10,20,50,100]"
                     v-model:page-size="listQuery.page_size"
                     v-model:current-page="listQuery.page"
                     :total="listRes.total">
      </el-pagination>
    </el-card>
  </div>
</template>

<script setup>
  import { onActivated, onMounted, ref, watch } from 'vue'
  import { useRepositories } from '@/views/audit/reponsitories'
  import { T } from '@/utils/i18n'
  import { showDetailModal } from '@/utils/peerDetailModal'

  const {
    listRes,
    listQuery,
    getList,
    handlerQuery,
    del,
    batchdel,
    toExport,
  } = useRepositories()

  const showDetail = (row) => {
    showDetailModal({
      title: `${T('AuditConnLog')} #${row.id}`,
      fields: [
        ['ID', row.id],
        [T('Peer'), `${row.peer_id || '—'}${row.peer_hostname ? ` (${row.peer_hostname})` : ''}`],
        [T('Owner'), row.peer_username || '—'],
        [T('FromPeer'), `${row.from_peer || row.from_inferred_peer_id || '—'}${row.from_inferred ? ' (~IP)' : ''}`],
        [T('FromName'), `${row.from_hostname || row.from_name || '—'}${row.from_username ? ` (${row.from_username})` : ''}`],
        [T('Ip'), row.ip || '—'],
        [T('Type'), row.type === 1 ? T('File') : T('Common')],
        ['UUID', row.uuid || '—'],
        ['Session ID', row.session_id || '—'],
        [T('CreatedAt'), row.created_at || '—'],
        [T('CloseTime'), row.close_time || '—'],
      ],
    })
  }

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

</style>
