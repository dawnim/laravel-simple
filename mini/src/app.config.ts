export default defineAppConfig({
  pages: [
    'pages/home',
    'pages/boards',
    'pages/topic',
    'pages/publish',
    'pages/messages',
    'pages/me',
    'pages/chat',
    'pages/lobby',
    'pages/profile',
    'pages/account',
    'pages/settings',
    'pages/bills',
    'pages/announcement'
  ],
  tabBar: {
    custom: true,
    color: '#76858a',
    selectedColor: '#087864',
    backgroundColor: '#ffffff',
    list: [
      { pagePath: 'pages/home', text: '广场' },
      { pagePath: 'pages/boards', text: '版块' },
      { pagePath: 'pages/messages', text: '消息' },
      { pagePath: 'pages/me', text: '我的' }
    ]
  },
  window: {
    navigationBarTitleText: '青屿社区',
    navigationBarBackgroundColor: '#ffffff',
    navigationBarTextStyle: 'black',
    backgroundColor: '#f4f7f7'
  },
  darkmode: true
})
