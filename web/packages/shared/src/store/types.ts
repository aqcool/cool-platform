import type { IAsyncRouteState } from './modules/asyncRoute'
import type { IUserState } from './modules/user'
import type { ITabsViewState } from './modules/tabsView'

export interface IStore {
  asyncRoute: IAsyncRouteState
  user: IUserState
  tabsView: ITabsViewState
  count: number
}
