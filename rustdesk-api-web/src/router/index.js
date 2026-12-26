import { createRouter, createWebHashHistory } from 'vue-router';

const constantRoutes = [
  {
    path: '/login',
    name: 'Login',
    meta: { title: 'Login' },
    component: () => import('@/views/login/login.vue'),
  },
  {
    path: '/register',
    name: 'Register',
    meta: { title: 'Register' },
    component: () => import('@/views/register/index.vue'),
  },
  {
    path: '/404',
    component: () => import('@/views/error-page/404.vue'),
    hidden: true,
  },
  {
    path: '/oauth/:code',
    meta: { title: 'OauthLogin' },
    component: () => import('@/views/oauth/login.vue'),
    hidden: true,
  },
  {
    path: '/oauth/bind/:code',
    meta: { title: 'OauthBind' },
    component: () => import('@/views/oauth/bind.vue'),
    hidden: true,
  },
];

export const asyncRoutes = [
  {
    path: '/',
    name: 'Overview',
    redirect: '/',
    meta: { title: 'Overview', icon: 'DataBoard' },
    component: () => import('@/layout/index.vue'),
    children: [
      {
        path: '/',
        name: 'Dashboard',
        meta: { title: 'Dashboard', icon: 'DataBoard' },
        component: () => import('@/views/index/index.vue'),
      },
    ],
  },
  {
    path: '/my',
    name: 'My',
    redirect: '/my/info',
    meta: { title: 'My', icon: 'UserFilled' },
    component: () => import('@/layout/index.vue'),
    children: [
      {
        path: '/my/info',
        name: 'MyInfo',
        meta: { title: 'Userinfo', icon: 'User' },
        component: () => import('@/views/my/info.vue'),
      },
      {
        path: '/my/peer',
        name: 'MyPeer',
        meta: { title: 'MyPeer', icon: 'Monitor' },
        component: () => import('@/views/my/peer/index.vue'),
      },
      {
        path: '/my/address_book',
        name: 'MyAddressBookList',
        meta: { title: 'AddressBooks', icon: 'Notebook' },
        component: () => import('@/views/my/address_book/index.vue'),
      },
      {
        path: '/my/address_book_collection',
        name: 'MyAddressBookCollection',
        meta: { title: 'AddressBookName', icon: 'Collection', scope: 'my' },
        component: () => import('@/views/address_book/collection.vue'),
      },
      {
        path: '/my/tag',
        name: 'MyTagList',
        meta: { title: 'Tags', icon: 'CollectionTag', scope: 'my' },
        component: () => import('@/views/tag/index.vue'),
      },
      {
        path: '/my/client_config',
        name: 'MyClientConfig',
        meta: { title: 'ClientConfig', icon: 'Cpu' },
        component: () => import('@/views/my/client_config.vue'),
      },
      {
        path: '/my/shareRecord',
        name: 'MyShareRecordList',
        meta: { title: 'ShareRecord', icon: 'Share', scope: 'my' },
        component: () => import('@/views/share_record/index.vue'),
      },
      {
        path: '/my/loginLog',
        name: 'MyLoginLog',
        meta: { title: 'LoginLog', icon: 'Clock', scope: 'my' },
        component: () => import('@/views/login/log.vue'),
      },
    ],
  },
  {
    path: '/user',
    name: 'User',
    redirect: '/user/peer',
    meta: { title: 'System', icon: 'Setting' },
    component: () => import('@/layout/index.vue'),
    children: [
      {
        path: '/user/peer',
        name: 'Peer',
        meta: { title: 'PeerManage', icon: 'Monitor' },
        component: () => import('@/views/peer/index.vue'),
      },
      {
        path: '/user/deviceGroup',
        name: 'DeviceGroup',
        meta: { title: 'DeviceGroupManage', icon: 'FolderOpened' },
        component: () => import('@/views/group/deviceGroupList.vue'),
      },
      {
        path: '/user/hub',
        name: 'UserHub',
        meta: { title: 'UsersSecurity', icon: 'User' },
        component: () => import('@/views/user/hub.vue'),
      },
      {
        path: '/user/address_book_hub',
        name: 'AddressBookHub',
        meta: { title: 'AddressBooksSystem', icon: 'Notebook' },
        component: () => import('@/views/address_book/hub.vue'),
      },
      {
        path: '/user/audit_hub',
        name: 'AuditHub',
        meta: { title: 'AuditLog', icon: 'Tickets' },
        component: () => import('@/views/audit/hub.vue'),
      },
      {
        path: '/user/loginLog',
        name: 'LoginLog',
        meta: { title: 'LoginLog', icon: 'Clock' },
        component: () => import('@/views/login/log.vue'),
      },
      {
        path: '/user/serverCmd',
        name: 'ServerCmd',
        meta: { title: 'ServerCmd', icon: 'Tools' },
        component: () => import('@/views/rustdesk/control.vue'),
      },
      // Direct routes kept hidden from sidebar so existing links/bookmarks continue to work.
      {
        path: '/user/index',
        name: 'UserList',
        meta: { title: 'UserManage', hide: true },
        component: () => import('@/views/user/index.vue'),
      },
      {
        path: '/user/add',
        name: 'UserAdd',
        meta: { title: 'UserAdd', hide: true },
        component: () => import('@/views/user/edit.vue'),
      },
      {
        path: '/user/edit/:id',
        name: 'UserEdit',
        meta: { title: 'UserEdit', hide: true },
        component: () => import('@/views/user/edit.vue'),
      },
      {
        path: '/user/group',
        name: 'UserGroup',
        meta: { title: 'GroupManage', hide: true },
        component: () => import('@/views/group/index.vue'),
      },
      {
        path: '/user/addressBook',
        name: 'UserAddressBook',
        meta: { title: 'AddressBookManage', hide: true },
        component: () => import('@/views/address_book/index.vue'),
      },
      {
        path: '/user/addressBookName',
        name: 'UserAddressBookName',
        meta: { title: 'AddressBookNameManage', hide: true },
        component: () => import('@/views/address_book/collection.vue'),
      },
      {
        path: '/user/tag',
        name: 'UserTag',
        meta: { title: 'TagsManage', hide: true },
        component: () => import('@/views/tag/index.vue'),
      },
      {
        path: '/user/shareRecord',
        name: 'ShareRecord',
        meta: { title: 'ShareRecord', hide: true },
        component: () => import('@/views/share_record/index.vue'),
      },
      {
        path: '/user/auditConn',
        name: 'AuditConn',
        meta: { title: 'AuditConnLog', hide: true },
        component: () => import('@/views/audit/connList.vue'),
      },
      {
        path: '/user/auditFile',
        name: 'AuditFile',
        meta: { title: 'AuditFileLog', hide: true },
        component: () => import('@/views/audit/fileList.vue'),
      },
      {
        path: '/user/userToken',
        name: 'UserToken',
        meta: { title: 'UserToken', hide: true },
        component: () => import('@/views/user/token.vue'),
      },
      {
        path: '/user/oauth',
        name: 'Oauth',
        meta: { title: 'OauthManage', hide: true },
        component: () => import('@/views/oauth/index.vue'),
      },
    ],
  },
];

export const lastRoutes = [{ path: '/:catchAll(.*)', redirect: '/404', meta: { hide: true } }];

export const router = createRouter({
  history: createWebHashHistory(),
  routes: constantRoutes,
});
