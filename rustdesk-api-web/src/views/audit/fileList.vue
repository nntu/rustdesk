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
      <el-table :data="listRes.list" v-loading="listRes.loading" border max-height="750" @selection-change="handleSelectionChange">
        <el-table-column type="selection" align="center" width="44"/>
        <el-table-column prop="id" label="ID" align="center" width="75"/>
        <el-table-column prop="type" :label="T('Type')" min-width="210">
          <template #default="{row}">
            <div style="display:flex;flex-direction:column;gap:3px;">
              <el-tag v-if="row.type === 1" type="warning" size="small">
                {{ T('ToRemote') }}: {{ row.from_peer }} → {{ row.peer_id }}
              </el-tag>
              <el-tag v-else size="small">
                {{ T('ToLocal') }}: {{ row.peer_id }} → {{ row.from_peer }}
              </el-tag>
              <span style="font-size:12px;color:var(--el-text-color-secondary);">{{ row.from_name || '—' }} · {{ row.ip || '—' }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="T('FileInfo')" min-width="220" show-overflow-tooltip>
          <template #default="{row}">
            <div style="display:flex;flex-direction:column;gap:2px;">
              <span>{{ row.path || '—' }}</span>
              <span style="font-size:12px;color:var(--el-text-color-secondary);">
                {{ row.num }} {{ T('Num') }} ·
                <template v-if="row.info?.files?.length">
                  {{ sizeFormat(row.info.files[0][1]) }}
                  <el-link v-if="row.info.files.length > 1" type="primary" :underline="false" style="font-size:12px;margin-left:4px;" @click="showAllFile(row.info.files)">
                    (+{{ row.info.files.length - 1 }})
                  </el-link>
                </template>
              </span>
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
    <el-dialog v-model="allFilesVisible" :title="T('File')">
      <el-table :data="showFiles" max-height="800px">
        <el-table-column type="index" :label="T('IndexNum')" width="120" align="center"></el-table-column>
        <el-table-column prop="0" :label="T('FileName')" align="center"></el-table-column>
        <el-table-column prop="1" :label="T('Size')" align="center">
          <template #default="{row:_row}">
            {{ sizeFormat(_row[1]) }}
          </template>
        </el-table-column>
      </el-table>
      <el-button @click="allFilesVisible=false" style="margin-top: 20px;width: 100%" type="primary">{{ T('Close') }}</el-button>
    </el-dialog>
  </div>
</template>

<script setup>
  import { onActivated, onMounted, ref, watch } from 'vue'
  import { useFileRepositories } from '@/views/audit/reponsitories'
  import { T } from '@/utils/i18n'
  import { sizeFormat } from '@/utils/file'
  import { showDetailModal } from '@/utils/peerDetailModal'

  const showDetail = (row) => {
    showDetailModal({
      title: `${T('AuditFileLog')} #${row.id}`,
      fields: [
        ['ID', row.id],
        [T('Peer'), row.peer_id || '—'],
        [T('FromPeer'), row.from_peer || '—'],
        [T('FromName'), row.from_name || '—'],
        [T('Ip'), row.ip || '—'],
        [T('Num'), row.num ?? 0],
        [T('Path'), row.path || '—'],
        ['UUID', row.uuid || '—'],
        [T('CreatedAt'), row.created_at || '—'],
      ],
    })
  }

  const showDirFileNum = 3
  const {
    listRes,
    listQuery,
    getList,
    handlerQuery,
    del,
    batchdel,
    toExport,
  } = useFileRepositories()

  onMounted(getList)
  onActivated(getList)

  watch(() => listQuery.page, getList)

  watch(() => listQuery.page_size, handlerQuery)

  const allFilesVisible = ref(false)
  const showFiles = ref([])
  const showAllFile = (files) => {
    showFiles.value = files
    allFilesVisible.value = true
  }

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
