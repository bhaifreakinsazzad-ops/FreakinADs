package com.example.ui.navigation

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AdminPanelSettings
import androidx.compose.material.icons.filled.AutoAwesome
import androidx.compose.material.icons.filled.Campaign
import androidx.compose.material.icons.filled.Dashboard
import androidx.compose.material.icons.filled.Psychology
import androidx.compose.material.icons.filled.ReceiptLong
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationRail
import androidx.compose.material3.NavigationRailItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import com.example.R
import com.example.ui.screens.AiStudioScreen
import com.example.ui.screens.CampaignsScreen
import com.example.ui.screens.ClientAnalyticsScreen
import com.example.ui.screens.DashboardScreen
import com.example.ui.screens.IntelligenceHubScreen
import com.example.ui.screens.OperationsHubScreen
import com.example.ui.screens.OrderDeskScreen
import com.example.ui.theme.LocalBrandExtras
import com.example.ui.viewmodel.MainViewModel
import kotlinx.serialization.Serializable

@Serializable data object DashboardRoute
@Serializable data object AiStudioRoute
@Serializable data object OrderDeskRoute
@Serializable data object CampaignsRoute
@Serializable data object OperationsHubRoute
@Serializable data object ClientAnalyticsRoute
@Serializable data object IntelligenceHubRoute

private data class TopTab<T : Any>(
    val route: T,
    val label: String,
    val icon: ImageVector,
    val tag: String
)

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun AppNavigation(viewModel: MainViewModel) {
    val extras = LocalBrandExtras.current
    val brand by viewModel.brand.collectAsStateWithLifecycle()
    val toast by viewModel.toastMessage.collectAsStateWithLifecycle()

    val navController = rememberNavController()
    val backStackEntry by navController.currentBackStackEntryAsState()
    val currentDest = backStackEntry?.destination
    val snackbarHostState = remember { SnackbarHostState() }

    LaunchedEffect(toast) {
        val msg = toast
        if (!msg.isNullOrBlank()) {
            snackbarHostState.showSnackbar(msg)
            viewModel.clearToast()
        }
    }

    val topTabs = remember {
        listOf(
            TopTab(DashboardRoute, "Dashboard", Icons.Default.Dashboard, "nav_dashboard"),
            TopTab(AiStudioRoute, "Studio", Icons.Default.AutoAwesome, "nav_ai_studio"),
            TopTab(OrderDeskRoute, "Orders", Icons.Default.ReceiptLong, "nav_order_desk"),
            TopTab(CampaignsRoute, "Campaigns", Icons.Default.Campaign, "nav_campaigns"),
            TopTab(OperationsHubRoute, "Ops Hub", Icons.Default.AdminPanelSettings, "nav_ops_hub")
        )
    }

    fun navigateTop(route: Any) {
        navController.navigate(route) {
            popUpTo(navController.graph.findStartDestination().id) {
                saveState = true
            }
            launchSingleTop = true
            restoreState = true
        }
    }

    val showChrome = currentDest?.hasRoute<ClientAnalyticsRoute>() != true &&
        currentDest?.hasRoute<IntelligenceHubRoute>() != true

    BoxWithConstraints(
        modifier = Modifier
            .fillMaxSize()
            .background(
                Brush.verticalGradient(
                    listOf(
                        MaterialTheme.colorScheme.background,
                        extras.sidebar
                    )
                )
            )
    ) {
        val isWide = maxWidth >= 600.dp

        Scaffold(
            containerColor = Color.Transparent,
            contentWindowInsets = WindowInsets.safeDrawing,
            snackbarHost = { SnackbarHost(snackbarHostState) },
            topBar = {
                if (showChrome) {
                    TopAppBar(
                        colors = TopAppBarDefaults.topAppBarColors(
                            containerColor = extras.sidebar.copy(alpha = 0.94f),
                            titleContentColor = MaterialTheme.colorScheme.onSurface
                        ),
                        title = {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Image(
                                    painter = painterResource(id = R.drawable.brand_logo),
                                    contentDescription = "${brand.name} logo",
                                    modifier = Modifier
                                        .size(34.dp)
                                        .clip(RoundedCornerShape(8.dp)),
                                    contentScale = ContentScale.Crop
                                )
                                Spacer(Modifier.width(10.dp))
                                Column {
                                    Text(
                                        text = "${brand.logoText} ${brand.name}",
                                        style = MaterialTheme.typography.titleMedium,
                                        maxLines = 1,
                                        overflow = TextOverflow.Ellipsis
                                    )
                                    Text(
                                        text = brand.tagline,
                                        style = MaterialTheme.typography.bodySmall,
                                        color = extras.muted,
                                        maxLines = 1,
                                        overflow = TextOverflow.Ellipsis
                                    )
                                }
                            }
                        },
                        actions = {
                            IconButton(
                                onClick = { navController.navigate(IntelligenceHubRoute) },
                                modifier = Modifier.testTag("topbar_intel_hub_button")
                            ) {
                                Icon(
                                    Icons.Default.Psychology,
                                    contentDescription = "Open Ad Intelligence Hub",
                                    tint = extras.accent
                                )
                            }
                        }
                    )
                }
            },
            bottomBar = {
                if (showChrome && !isWide) {
                    NavigationBar(containerColor = extras.sidebar) {
                        topTabs.forEach { tab ->
                            val selected = currentDest?.hasRoute(tab.route::class) == true
                            NavigationBarItem(
                                selected = selected,
                                onClick = { navigateTop(tab.route) },
                                icon = { Icon(tab.icon, contentDescription = tab.label) },
                                label = { Text(tab.label, maxLines = 1, overflow = TextOverflow.Ellipsis) },
                                modifier = Modifier.testTag(tab.tag)
                            )
                        }
                    }
                }
            }
        ) { innerPadding ->
            Row(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(innerPadding)
            ) {
                if (showChrome && isWide) {
                    NavigationRail(
                        containerColor = extras.sidebar,
                        modifier = Modifier.fillMaxHeight()
                    ) {
                        topTabs.forEach { tab ->
                            val selected = currentDest?.hasRoute(tab.route::class) == true
                            NavigationRailItem(
                                selected = selected,
                                onClick = { navigateTop(tab.route) },
                                icon = { Icon(tab.icon, contentDescription = tab.label) },
                                label = { Text(tab.label) },
                                modifier = Modifier.testTag(tab.tag)
                            )
                        }
                    }
                }

                Box(
                    modifier = Modifier.fillMaxSize(),
                    contentAlignment = Alignment.TopCenter
                ) {
                    Box(modifier = Modifier.fillMaxSize().widthIn(max = 840.dp)) {
                        NavHost(
                            navController = navController,
                            startDestination = DashboardRoute
                        ) {
                            composable<DashboardRoute> {
                                DashboardScreen(
                                    viewModel = viewModel,
                                    onOpenAnalytics = { navController.navigate(ClientAnalyticsRoute) },
                                    onOpenIntelHub = { navController.navigate(IntelligenceHubRoute) },
                                    onOpenAiStudio = { navigateTop(AiStudioRoute) },
                                    onOpenOrderDesk = { navigateTop(OrderDeskRoute) }
                                )
                            }
                            composable<AiStudioRoute> {
                                AiStudioScreen(
                                    viewModel = viewModel,
                                    onJumpToOrderDesk = { navigateTop(OrderDeskRoute) }
                                )
                            }
                            composable<OrderDeskRoute> {
                                OrderDeskScreen(viewModel = viewModel)
                            }
                            composable<CampaignsRoute> {
                                CampaignsScreen(viewModel = viewModel)
                            }
                            composable<OperationsHubRoute> {
                                OperationsHubScreen(viewModel = viewModel)
                            }
                            composable<ClientAnalyticsRoute> {
                                ClientAnalyticsScreen(
                                    viewModel = viewModel,
                                    onBack = { navController.popBackStack() }
                                )
                            }
                            composable<IntelligenceHubRoute> {
                                IntelligenceHubScreen(
                                    viewModel = viewModel,
                                    onSendVoiceBriefToOrder = { brief ->
                                        viewModel.prefillOrderDesk("google_campaign", brief, 1500.0)
                                        navController.popBackStack()
                                        navigateTop(OrderDeskRoute)
                                    },
                                    onBack = { navController.popBackStack() }
                                )
                            }
                        }
                    }
                }
            }
        }
    }
}
