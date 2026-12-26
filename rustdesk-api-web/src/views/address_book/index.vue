<template>
  <div>
    <el-card class="list-query" shadow="hover">
      <el-form inline label-width="120px">
        <el-form-item :label="T('Owner')">
          <el-select v-model="listQuery.user_id" clearable @change="changeQueryUser">
            <el-option
                v-for="item in allUsers"
                :key="item.id"
                :label="item.username"
                :value="item.id"
            ></el-option>
          </el-select>
        </el-form-item>
        <el-form-item :label="T('AddressBookName')">
          <el-select v-model="listQuery.collection_id" clearable>
            <el-option :value="0" :label="T('MyAddressBook')"></el-option>
            <el-option v-for="c in collectionListRes.list" :key="c.id" :label="c.name" :value="c.id"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item :label="T('Id')">
          <el-input v-model="listQuery.id" clearable></el-input>
        </el-form-item>
        <el-form-item :label="T('Username')">
          <el-input v-model="listQuery.username" clearable></el-input>
        </el-form-item>
        <el-form-item :label="T('Hostname')">
          <el-input v-model="listQuery.hostname" clearable></el-input>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handlerQuery">{{ T('Filter') }}</el-button>
          <el-button type="danger" @click="toAdd">{{ T('Add') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>
    <el-card class="list-body" shadow="hover">
      <!--      <el-tag type="danger" style="margin-bottom: 10px">It is not recommended to operate the address book here, as it may cause the data to be out of sync.</el-tag>-->
      <el-table :data="listRes.list" v-loading="listRes.loading" border>
        <el-table-column prop="id" label="ID" min-width="155">
          <template #default="{row}">
            <div style="display:flex;flex-direction:column;gap:2px;line-height:1.3;">
              <div style="display:inline-flex;align-items:center;gap:4px;">
                <PlatformIcons :name="platformList.find(p=>p.label===row.platform)?.icon" style="width:16px;height:16px;display:inline-block" color="var(--basicBlack)"/>
                <span style="font-weight:500;">{{ row.id }}</span>
                <el-icon style="cursor:pointer" @click="handleClipboard(row.id, $event)"><CopyDocument/></el-icon>
              </div>
              <span v-if="row.alias" style="font-size:12px;color:var(--el-text-color-secondary);">{{ row.alias }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="T('Owner')" align="center" width="120">
          <template #default="{row}">
            <span v-if="row.user_id"><el-tag size="small">{{ allUsers?.find(u => u.id === row.user_id)?.username }}</el-tag></span>
          </template>
        </el-table-column>
        <el-table-column prop="collection_id" :label="T('AddressBookName')" min-width="160">
          <template #default="{row}">
            <el-tag v-if="row.collection_id === 0" type="info" size="small">{{ T('PersonalBookBadge') }}</el-tag>
            <template v-else>
              <el-tag type="success" size="small">{{ T('SharedBookBadge') }}</el-tag>
              <span style="margin-left: 6px">{{ row.collection?.name }}</span>
            </template>
          </template>
        </el-table-column>
        <el-table-column :label="`${T('Hostname')} / ${T('Username')}`" min-width="150" show-overflow-tooltip>
          <template #default="{row}">
            <div style="display:flex;flex-direction:column;gap:2px;line-height:1.3;">
              <span style="font-weight:500;">{{ row.hostname || '—' }}</span>
              <span style="font-size:12px;color:var(--el-text-color-secondary);">{{ row.username || '—' }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="tags" :label="T('Tags')" min-width="110" show-overflow-tooltip/>
        <el-table-column :label="T('Actions')" align="center" class-name="table-actions" width="215">
          <template #default="{row}">
            <div style="display:inline-flex;align-items:center;gap:6px;">
              <el-button size="small" type="success" @click="connectByClient(row.id)">{{ T('Link') }}</el-button>
              <el-button size="small" @click="showDetail(row)">{{ T('Details') || 'Chi tiết' }}</el-button>
              <el-dropdown trigger="click">
                <el-button size="small">▾</el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item v-if="appStore.setting.appConfig.web_client" @click="toWebClientLink(row)">Web Client</el-dropdown-item>
                    <el-dropdown-item @click="toEdit(row)">{{ T('Edit') }}</el-dropdown-item>
                    <el-dropdown-item divided style="color:var(--el-color-danger);" @click="del(row)">{{ T('Delete') }}</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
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
    <el-dialog v-model="formVisible" width="800" :title="!formData.row_id?T('Create') :T('Update') ">
      <el-form class="dialog-form" ref="form" :model="formData" label-width="120px">
        <el-form-item :label="T('Owner')" prop="user_id" required>
          <el-select v-model="formData.user_id" @change="changeUserForUpdate">
            <el-option
                v-for="item in allUsers"
                :key="item.id"
                :label="item.username"
                :value="item.id"
            ></el-option>
          </el-select>
        </el-form-item>
        <el-form-item :label="T('AddressBookName')">
          <el-select v-model="formData.collection_id" clearable @change="changeCollectionForUpdate">
            <el-option :value="0" :label="T('MyAddressBook')"></el-option>
            <el-option v-for="c in collectionListResForUpdate.list" :key="c.id" :label="c.name" :value="c.id"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="ID" prop="id" required>
          <el-input v-model="formData.id"></el-input>
        </el-form-item>
        <el-form-item :label="T('Username')" prop="username">
          <el-input v-model="formData.username"></el-input>
        </el-form-item>
        <el-form-item :label="T('Alias')" prop="alias">
          <el-input v-model="formData.alias"></el-input>
        </el-form-item>
        <el-form-item :label="T('Hash')" prop="hash">
          <el-input v-model="formData.hash"></el-input>
        </el-form-item>
        <el-form-item :label="T('Hostname')" prop="hostname">
          <el-input v-model="formData.hostname"></el-input>
        </el-form-item>
        <!--        <el-form-item :label="T('LoginName')" prop="loginName">
                  <el-input v-model="formData.loginName"></el-input>
                </el-form-item>
                <el-form-item :label="T('Password')" prop="password">
                  <el-input v-model="formData.password"></el-input>
                </el-form-item>-->
        <el-form-item :label="T('Platform')" prop="platform">
          <el-select v-model="formData.platform">
            <el-option
                v-for="item in platformList"
                :key="item.value"
                :label="item.label"
                :value="item.value"
            ></el-option>
          </el-select>
        </el-form-item>

        <el-form-item :label="T('Tags')" prop="tags">
          <el-select v-model="formData.tags" multiple>
            <el-option
                v-for="item in tagListRes.list"
                :key="item.name"
                :label="item.name"
                :value="item.name"
            ></el-option>
          </el-select>
        </el-form-item>
        <!-- <el-form-item label="forced relay" prop="forceAlwaysRelay" required>
                <el-switch v-model="formData.forceAlwaysRelay"></el-switch>
              </el-form-item>
         <el-form-item label="online" prop="online">
                <el-switch v-model="formData.online"></el-switch>
              </el-form-item>
              <el-form-item label="rdp port" prop="rdpPort">
                <el-input v-model="formData.rdpPort"></el-input>
              </el-form-item>
              <el-form-item label="rdpusername" prop="rdpUsername">
                <el-input v-model="formData.rdpUsername"></el-input>
              </el-form-item>
              <el-form-item label="same server" prop="sameServer">
                <el-switch v-model="formData.sameServer"></el-switch>
              </el-form-item>-->

        <el-form-item>
          <el-button @click="formVisible = false">{{ T('Cancel') }}</el-button>
          <el-button @click="submit" type="primary">{{ T('Submit') }}</el-button>
        </el-form-item>
      </el-form>
    </el-dialog>
    <!--    <el-dialog v-model="shareToWebClientVisible" width="900" :close-on-click-modal="false">
          <shareByWebClient :id="shareToWebClientForm.id"
                            :hash="shareToWebClientForm.hash"
                            @cancel="shareToWebClientVisible=false"
                            @success=""/>
        </el-dialog>-->
  </div>
</template>

<script setup>
  import { onActivated, onMounted, watch } from 'vue'
  import { useRepositories } from '@/views/address_book/index'
  import { toWebClientLink } from '@/utils/webclient'
  import { T } from '@/utils/i18n'
  import { useRoute } from 'vue-router'
  import { connectByClient } from '@/utils/peer'
  import { useAppStore } from '@/store/app'
  import { handleClipboard } from '@/utils/clipboard'
  import { CopyDocument } from '@element-plus/icons-vue'
  import PlatformIcons from '@/components/icons/platform.vue'
  import { loadAllUsers } from '@/global'
  import { showDetailModal } from '@/utils/peerDetailModal'

  const showDetail = (row) => {
    showDetailModal({
      title: `${T('AddressBook')} · ${row.id}`,
      fields: [
        ['ID', row.id],
        [T('Alias'), row.alias || '—'],
        [T('Owner'), allUsers.value?.find(u => u.id === row.user_id)?.username || '—'],
        [T('AddressBookName'), row.collection_id === 0 ? T('MyAddressBook') : (row.collection?.name || '—')],
        [T('Hostname'), row.hostname || '—'],
        [T('Username'), row.username || '—'],
        [T('Platform'), row.platform || '—'],
        [T('Version'), row.peer?.version || '—'],
        [T('Tags'), Array.isArray(row.tags) ? row.tags.join(', ') : (row.tags || '—')],
        [T('Hash'), row.hash || '—'],
      ],
    })
  }

  const appStore = useAppStore()
  const route = useRoute()
  const { allUsers, getAllUsers } = loadAllUsers()

  const {
    listRes,
    listQuery,
    getList,
    handlerQuery,
    collectionListRes,

    del,
    formVisible,
    platformList,
    formData,
    toEdit,
    toAdd,
    submit,
    changeUserForUpdate,
    changeCollectionForUpdate,
    collectionListResForUpdate,
    tagListRes,

    changeQueryUser,
  } = useRepositories('admin')

  if (route.query?.user_id) {
    listQuery.user_id = parseInt(route.query.user_id)
  }
  onMounted(getAllUsers)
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
