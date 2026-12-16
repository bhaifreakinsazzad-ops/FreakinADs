package com.example.ui.screens

import android.graphics.Bitmap
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AutoAwesome
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.PhotoLibrary
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Verified
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.ScrollableTabRow
import androidx.compose.material3.Surface
import androidx.compose.material3.Tab
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.R
import com.example.data.local.ConnectionSettings
import com.example.data.model.AiUiState
import com.example.data.model.BrandSuggestion
import com.example.data.model.OpsCopilotResult
import com.example.data.model.OrderStatuses
import com.example.ui.components.AiErrorBanner
import com.example.ui.components.GlassCard
import com.example.ui.components.GradientActionButton
import com.example.ui.components.KpiTile
import com.example.ui.components.StatusPill
import com.example.ui.components.decodeBitmapFromUri
import com.example.ui.theme.LocalBrandExtras
import com.example.ui.theme.MonoFontFamily
import com.example.ui.viewmodel.MainViewModel

@Composable
fun OperationsHubScreen(viewModel: MainViewModel) {
    val extras = LocalBrandExtras.current
    val context = LocalContext.current

    val orders by viewModel.allOrders.collectAsStateWithLifecycle()
    val orderStats by viewModel.orderStats.collectAsStateWithLifecycle()
    val opsUnlocked by viewModel.opsUnlocked.collectAsStateWithLifecycle()
    val opsCopilotState by viewModel.opsCopilotState.collectAsStateWithLifecycle()
    val platforms by viewModel.platforms.collectAsStateWithLifecycle()
    val snapshots by viewModel.snapshots.collectAsStateWithLifecycle()
    val ocrState by viewModel.ocrState.collectAsStateWithLifecycle()
    val brand by viewModel.brand.collectAsStateWithLifecycle()
    val brandSuggestState by viewModel.brandSuggestState.collectAsStateWithLifecycle()
    val connSettings by viewModel.connectionSettings.collectAsStateWithLifecycle()

    var selectedTab by remember { mutableIntStateOf(0) }
    val tabs = listOf("Ops Console", "FreakinWallet", "Health & Snapshots", "Branding & GHL")

    // Ops state
    var tokenInput by remember { mutableStateOf("") }
    var deliveryNotes by remember { mutableStateOf<Map<String, String>>(emptyMap()) }
    var activeCopilotOrderId by remember { mutableStateOf<String?>(null) }

    // Wallet BDT converter + standalone OCR
    var usdAmount by remember { mutableStateOf("147") }
    var bdtAmount by remember { mutableStateOf("17934") }
    var walletSms by remember { mutableStateOf("") }
    var walletBitmap by remember { mutableStateOf<Bitmap?>(null) }
    val walletImagePicker = rememberLauncherForActivityResult(ActivityResultContracts.PickVisualMedia()) { uri ->
        if (uri != null) {
            val bmp = decodeBitmapFromUri(context, uri)
            walletBitmap = bmp
            if (bmp != null) {
                viewModel.scanBanglaReceipt(bmp, walletSms, bdtAmount.toDoubleOrNull() ?: 17934.0)
            }
        }
    }

    // Branding form state synced with current brand
    var bName by remember(brand) { mutableStateOf(brand.name) }
    var bTagline by remember(brand) { mutableStateOf(brand.tagline) }
    var bOwner by remember(brand) { mutableStateOf(brand.owner) }
    var bLogoText by remember(brand) { mutableStateOf(brand.logoText) }
    var bPrimary by remember(brand) { mutableStateOf(brand.primaryColor) }
    var bAccent by remember(brand) { mutableStateOf(brand.accentColor) }
    var bDomain by remember(brand) { mutableStateOf(brand.domain) }
    var bEmail by remember(brand) { mutableStateOf(brand.supportEmail) }
    var bPhone by remember(brand) { mutableStateOf(brand.supportPhone) }
    var brandSeed by remember { mutableStateOf("Luxury Aesthetics & MedSpa") }

    // GHL Settings
    var ghlToken by remember(connSettings) { mutableStateOf(connSettings.ghlToken) }
    var ghlLocation by remember(connSettings) { mutableStateOf(connSettings.ghlLocationId) }
    var ghlBaseUrl by remember(connSettings) { mutableStateOf(connSettings.ghlBaseUrl) }
    var opsToken by remember(connSettings) { mutableStateOf(connSettings.opsToken) }

    Column(modifier = Modifier.fillMaxSize()) {
        Surface(color = extras.sidebar) {
            Column(modifier = Modifier.padding(top = 12.dp)) {
                Text(
                    "Agency Operations & Branding",
                    style = MaterialTheme.typography.headlineMedium,
                    modifier = Modifier.padding(horizontal = 16.dp)
                )
                ScrollableTabRow(selectedTabIndex = selectedTab, containerColor = extras.sidebar, edgePadding = 12.dp) {
                    tabs.forEachIndexed { idx, t ->
                        Tab(selected = selectedTab == idx, onClick = { selectedTab = idx }, text = { Text(t) })
                    }
                }
            }
        }

        when (selectedTab) {
            // 0: Ops Fulfillment Console
            0 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                if (!opsUnlocked) {
                    item {
                        GlassCard(highlightBorder = true) {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                Icon(Icons.Default.Lock, contentDescription = null, tint = extras.amber)
                                Text("Ops Console Locked", style = MaterialTheme.typography.titleMedium)
                            }
                            Spacer(Modifier.height(8.dp))
                            OutlinedTextField(
                                value = tokenInput,
                                onValueChange = { tokenInput = it },
                                label = { Text("Enter OPS_TOKEN") },
                                modifier = Modifier.fillMaxWidth().testTag("ops_token_input"),
                                singleLine = true
                            )
                            Spacer(Modifier.height(8.dp))
                            Button(
                                onClick = { viewModel.unlockOps(tokenInput) },
                                colors = ButtonDefaults.buttonColors(containerColor = extras.primary),
                                modifier = Modifier.fillMaxWidth().testTag("unlock_ops_button")
                            ) {
                                Text("Unlock Fulfillment Queue")
                            }
                        }
                    }
                } else {
                    item {
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
                            KpiTile("Open Orders", "${orderStats.open}", "${orderStats.overdue} overdue", Modifier.weight(1f), extras.amber)
                            KpiTile("Delivered", "${orderStats.delivered}", "${"%.1f".format(orderStats.avgRating)}★ avg", Modifier.weight(1f), extras.emerald)
                        }
                    }

                    items(orders, key = { it.id }) { order ->
                        GlassCard {
                            Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                                Column(modifier = Modifier.weight(1f)) {
                                    Text("${order.ref} · ${order.priority}", style = MaterialTheme.typography.labelLarge.copy(fontFamily = MonoFontFamily), color = extras.accent)
                                    Text("${order.clientName} (${order.serviceType})", style = MaterialTheme.typography.titleMedium)
                                }
                                Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(4.dp)) {
                                    StatusPill(order.status)
                                    StatusPill(order.paymentStatus)
                                }
                            }
                            if (!order.transactionId.isNullOrBlank()) {
                                Spacer(Modifier.height(4.dp))
                                Text(
                                    "Bangla QR TrxID: ${order.transactionId} · Sender: ${order.senderPhone ?: "N/A"} · ৳${order.amountBdt?.toInt() ?: 0}",
                                    style = MaterialTheme.typography.bodySmall,
                                    color = extras.amber
                                )
                            }

                            // Internal intake checklists (Ops only!)
                            val internalNotes = order.timeline.filter { it.internal }
                            if (internalNotes.isNotEmpty()) {
                                Spacer(Modifier.height(6.dp))
                                Surface(shape = RoundedCornerShape(10.dp), color = extras.sidebar.copy(alpha = 0.7f)) {
                                    Column(modifier = Modifier.padding(10.dp)) {
                                        Text("INTERNAL OPS CHECKLIST", style = MaterialTheme.typography.labelSmall, color = extras.primary)
                                        internalNotes.forEach { ev ->
                                            Text("• ${ev.title}: ${ev.message}", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                                        }
                                    }
                                }
                            }

                            Spacer(Modifier.height(8.dp))
                            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.horizontalScroll(rememberScrollState())) {
                                if (order.paymentStatus != "PAID") {
                                    OutlinedButton(onClick = { viewModel.verifyOrderPayment(order) }) {
                                        Icon(Icons.Default.Verified, contentDescription = null, modifier = Modifier.size(16.dp))
                                        Spacer(Modifier.width(4.dp))
                                        Text("Verify Payment ✅")
                                    }
                                }
                                OutlinedButton(
                                    onClick = {
                                        activeCopilotOrderId = order.id
                                        viewModel.runOpsCopilot(order)
                                    }
                                ) {
                                    Icon(Icons.Default.AutoAwesome, contentDescription = null, modifier = Modifier.size(16.dp))
                                    Spacer(Modifier.width(4.dp))
                                    Text("AI Ops Co-Pilot")
                                }
                            }

                            if (activeCopilotOrderId == order.id) {
                                when (val s = opsCopilotState) {
                                    is AiUiState.Loading -> {
                                        Spacer(Modifier.height(6.dp))
                                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                            CircularProgressIndicator(modifier = Modifier.size(16.dp), strokeWidth = 2.dp)
                                            Text("Drafting specialist QA & delivery note...", style = MaterialTheme.typography.bodySmall)
                                        }
                                    }
                                    is AiUiState.Success<OpsCopilotResult> -> {
                                        Spacer(Modifier.height(6.dp))
                                        Surface(shape = RoundedCornerShape(10.dp), color = extras.primary.copy(alpha = 0.14f)) {
                                            Column(modifier = Modifier.padding(10.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                                                Text("Suggested Delivery Note:", style = MaterialTheme.typography.labelSmall, color = extras.accent)
                                                Text(s.data.deliveryNote, style = MaterialTheme.typography.bodySmall)
                                                Button(
                                                    onClick = { deliveryNotes = deliveryNotes + (order.id to s.data.deliveryNote) },
                                                    colors = ButtonDefaults.buttonColors(containerColor = extras.primary)
                                                ) {
                                                    Text("Apply Note")
                                                }
                                            }
                                        }
                                    }
                                    is AiUiState.Error -> AiErrorBanner(s.message)
                                    else -> {}
                                }
                            }

                            if (order.status !in listOf(OrderStatuses.COMPLETED, OrderStatuses.CANCELLED)) {
                                Spacer(Modifier.height(8.dp))
                                val note = deliveryNotes[order.id] ?: ""
                                OutlinedTextField(
                                    value = note,
                                    onValueChange = { deliveryNotes = deliveryNotes + (order.id to it) },
                                    label = { Text("Delivery Note / Stage Message") },
                                    modifier = Modifier.fillMaxWidth()
                                )
                                Spacer(Modifier.height(6.dp))
                                Row(horizontalArrangement = Arrangement.spacedBy(6.dp), modifier = Modifier.horizontalScroll(rememberScrollState())) {
                                    listOf(OrderStatuses.QUEUED, OrderStatuses.IN_PROGRESS, OrderStatuses.REVIEW, OrderStatuses.DELIVERED).forEach { next ->
                                        Button(
                                            onClick = {
                                                viewModel.advanceOrder(
                                                    order = order,
                                                    targetStatus = next,
                                                    message = note.ifBlank { "Moved to $next" },
                                                    deliveryNote = if (next == OrderStatuses.DELIVERED) note.ifBlank { "Campaign QA passed & live." } else null
                                                )
                                            },
                                            colors = ButtonDefaults.buttonColors(
                                                containerColor = if (next == OrderStatuses.DELIVERED) extras.emerald else extras.surfaceElevated
                                            )
                                        ) {
                                            Text(next.replace("_", " "), style = MaterialTheme.typography.labelSmall)
                                        }
                                    }
                                    OutlinedButton(onClick = { viewModel.cancelOrder(order, "Cancelled by agency ops") }) {
                                        Text("Cancel", color = extras.danger)
                                    }
                                }
                            }
                        }
                    }
                }
            }

            // 1: FreakinWallet & Bangla QR OCR
            1 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                item {
                    GlassCard(highlightBorder = true) {
                        Text("FreakinWallet · USD ↔ BDT (1:122)", style = MaterialTheme.typography.titleMedium)
                        Spacer(Modifier.height(8.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                            OutlinedTextField(
                                value = usdAmount,
                                onValueChange = { v ->
                                    usdAmount = v
                                    v.toDoubleOrNull()?.let { bdtAmount = (it * 122).toInt().toString() }
                                },
                                label = { Text("USD ($)") },
                                modifier = Modifier.weight(1f),
                                singleLine = true
                            )
                            OutlinedTextField(
                                value = bdtAmount,
                                onValueChange = { v ->
                                    bdtAmount = v
                                    v.toDoubleOrNull()?.let { usdAmount = "%.2f".format(it / 122.0) }
                                },
                                label = { Text("BDT (৳)") },
                                modifier = Modifier.weight(1f),
                                singleLine = true
                            )
                        }
                        Spacer(Modifier.height(10.dp))
                        Image(
                            painter = painterResource(id = R.drawable.payment_qr),
                            contentDescription = "Bangla QR Payment Code",
                            modifier = Modifier.fillMaxWidth().height(210.dp).clip(RoundedCornerShape(12.dp)).background(Color.White),
                            contentScale = ContentScale.Fit
                        )
                        Spacer(Modifier.height(8.dp))
                        Text("Supports Pathao Pay, bKash, Nagad, Rocket & Upay via Bangla QR.", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                    }
                }

                item {
                    GlassCard {
                        Text("Gemini Vision Receipt Verifier", style = MaterialTheme.typography.titleMedium)
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(
                            value = walletSms,
                            onValueChange = { walletSms = it },
                            label = { Text("Paste Payment SMS or Upload Screenshot") },
                            modifier = Modifier.fillMaxWidth()
                        )
                        Spacer(Modifier.height(8.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.fillMaxWidth()) {
                            OutlinedButton(
                                onClick = { walletImagePicker.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly)) },
                                modifier = Modifier.weight(1f)
                            ) {
                                Icon(Icons.Default.PhotoLibrary, contentDescription = null, modifier = Modifier.size(16.dp))
                                Spacer(Modifier.width(4.dp))
                                Text("Pick Screenshot")
                            }
                            GradientActionButton(
                                text = "Run OCR",
                                onClick = { viewModel.scanBanglaReceipt(walletBitmap, walletSms, bdtAmount.toDoubleOrNull() ?: 17934.0) },
                                enabled = walletBitmap != null || walletSms.isNotBlank(),
                                modifier = Modifier.weight(1f)
                            )
                        }
                        when (val s = ocrState) {
                            is AiUiState.Loading -> {
                                Spacer(Modifier.height(8.dp))
                                CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                            }
                            is AiUiState.Success -> {
                                Spacer(Modifier.height(8.dp))
                                val r = s.data
                                Text(
                                    "TrxID: ${r.transactionId} · Gateway: ${r.gateway} · ৳${r.amountBdt.toInt()} · Sender: ${r.senderPhone}",
                                    style = MaterialTheme.typography.bodyMedium,
                                    color = extras.emerald
                                )
                            }
                            is AiUiState.Error -> {
                                Spacer(Modifier.height(8.dp))
                                AiErrorBanner(s.message)
                            }
                            else -> {}
                        }
                    }
                }
            }

            // 2: Platform Health & Attribution Snapshots
            2 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                item {
                    Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                        Text("Platform Health Board", style = MaterialTheme.typography.titleMedium)
                        OutlinedButton(onClick = { viewModel.refreshAgencyData(runProbes = true) }) {
                            Icon(Icons.Default.Refresh, contentDescription = null, modifier = Modifier.size(16.dp))
                            Spacer(Modifier.width(4.dp))
                            Text("Run Live Probes")
                        }
                    }
                }
                items(platforms, key = { it.key }) { p ->
                    GlassCard {
                        Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(p.label, style = MaterialTheme.typography.titleMedium)
                                Text(p.blurb, style = MaterialTheme.typography.bodySmall, color = extras.muted)
                                p.probe?.let { pr ->
                                    Text("Probe HTTP ${pr.code} (${pr.ms}ms): ${pr.detail}", style = MaterialTheme.typography.bodySmall, color = extras.accent)
                                }
                            }
                            StatusPill(p.status)
                        }
                    }
                }
                item {
                    Text("Attribution Snapshots", style = MaterialTheme.typography.titleMedium)
                }
                items(snapshots, key = { it.id }) { snap ->
                    GlassCard {
                        Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(snap.name, style = MaterialTheme.typography.titleMedium)
                                Text("Leads: ${snap.leads} · Spend $${snap.spend.toInt()}", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                            }
                            Text("${snap.roi}x ROAS", style = MaterialTheme.typography.labelLarge.copy(fontFamily = MonoFontFamily), color = extras.emerald)
                        }
                    }
                }
            }

            // 3: White-Label Branding Studio & GHL Token Config
            3 -> LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                item {
                    GlassCard(highlightBorder = true) {
                        Text("White-Label Agency Brand Studio", style = MaterialTheme.typography.titleMedium)
                        Spacer(Modifier.height(8.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                            OutlinedTextField(value = brandSeed, onValueChange = { brandSeed = it }, label = { Text("Niche Seed for AI") }, modifier = Modifier.weight(1f))
                            Button(
                                onClick = { viewModel.generateBrandIdeas(brandSeed) },
                                colors = ButtonDefaults.buttonColors(containerColor = extras.accent)
                            ) {
                                Text("AI Ideas")
                            }
                        }
                        when (val s = brandSuggestState) {
                            is AiUiState.Loading -> {
                                Spacer(Modifier.height(6.dp))
                                Text("Generating brand kits...", style = MaterialTheme.typography.bodySmall)
                            }
                            is AiUiState.Success<List<BrandSuggestion>> -> {
                                Spacer(Modifier.height(8.dp))
                                Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.horizontalScroll(rememberScrollState())) {
                                    s.data.forEach { idea ->
                                        FilterChip(
                                            selected = false,
                                            onClick = {
                                                bName = idea.name
                                                bTagline = idea.tagline
                                                bLogoText = idea.logoText
                                                bPrimary = idea.primaryColor
                                                bAccent = idea.accentColor
                                            },
                                            label = { Text("${idea.logoText} ${idea.name}") }
                                        )
                                    }
                                }
                            }
                            is AiUiState.Error -> AiErrorBanner(s.message)
                            else -> {}
                        }
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(value = bName, onValueChange = { bName = it }, label = { Text("Brand Name") }, modifier = Modifier.fillMaxWidth())
                        Spacer(Modifier.height(6.dp))
                        OutlinedTextField(value = bTagline, onValueChange = { bTagline = it }, label = { Text("Tagline") }, modifier = Modifier.fillMaxWidth())
                        Spacer(Modifier.height(6.dp))
                        OutlinedTextField(value = bOwner, onValueChange = { bOwner = it }, label = { Text("Owner / Agency Entity") }, modifier = Modifier.fillMaxWidth())
                        Spacer(Modifier.height(6.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            OutlinedTextField(value = bPrimary, onValueChange = { bPrimary = it }, label = { Text("Primary Hex") }, modifier = Modifier.weight(1f))
                            OutlinedTextField(value = bAccent, onValueChange = { bAccent = it }, label = { Text("Accent Hex") }, modifier = Modifier.weight(1f))
                        }
                        Spacer(Modifier.height(6.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            OutlinedTextField(value = bEmail, onValueChange = { bEmail = it }, label = { Text("Support Email") }, modifier = Modifier.weight(1f))
                            OutlinedTextField(value = bPhone, onValueChange = { bPhone = it }, label = { Text("Support Phone") }, modifier = Modifier.weight(1f))
                        }
                        Spacer(Modifier.height(10.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.fillMaxWidth()) {
                            OutlinedButton(onClick = { viewModel.resetBrand() }, modifier = Modifier.weight(1f)) {
                                Text("Reset Default")
                            }
                            GradientActionButton(
                                text = "Save Brand Theme",
                                onClick = {
                                    viewModel.saveBrand(
                                        brand.copy(
                                            name = bName,
                                            tagline = bTagline,
                                            owner = bOwner,
                                            logoText = bLogoText,
                                            primaryColor = bPrimary,
                                            accentColor = bAccent,
                                            domain = bDomain,
                                            supportEmail = bEmail,
                                            supportPhone = bPhone
                                        )
                                    )
                                },
                                modifier = Modifier.weight(1f),
                                testTag = "save_brand_button"
                            )
                        }
                    }
                }

                item {
                    GlassCard {
                        Text("GoHighLevel Live Connector (Optional)", style = MaterialTheme.typography.titleMedium)
                        Text("Leave blank to stay in Instant Demo Mode.", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                        Spacer(Modifier.height(8.dp))
                        OutlinedTextField(value = ghlToken, onValueChange = { ghlToken = it }, label = { Text("GHL_TOKEN") }, modifier = Modifier.fillMaxWidth(), singleLine = true)
                        Spacer(Modifier.height(6.dp))
                        OutlinedTextField(value = ghlLocation, onValueChange = { ghlLocation = it }, label = { Text("GHL_LOCATION_ID") }, modifier = Modifier.fillMaxWidth(), singleLine = true)
                        Spacer(Modifier.height(6.dp))
                        OutlinedTextField(value = ghlBaseUrl, onValueChange = { ghlBaseUrl = it }, label = { Text("GHL_BASE_URL") }, modifier = Modifier.fillMaxWidth(), singleLine = true)
                        Spacer(Modifier.height(6.dp))
                        OutlinedTextField(value = opsToken, onValueChange = { opsToken = it }, label = { Text("OPS_TOKEN (Optional Lock)") }, modifier = Modifier.fillMaxWidth(), singleLine = true)
                        Spacer(Modifier.height(10.dp))
                        Button(
                            onClick = {
                                viewModel.saveConnectionSettings(
                                    ConnectionSettings(ghlToken, ghlLocation, ghlBaseUrl, opsToken)
                                )
                            },
                            colors = ButtonDefaults.buttonColors(containerColor = extras.primary),
                            modifier = Modifier.fillMaxWidth()
                        ) {
                            Icon(Icons.Default.CheckCircle, contentDescription = null, modifier = Modifier.size(16.dp))
                            Spacer(Modifier.width(6.dp))
                            Text("Save Connector Settings")
                        }
                        Spacer(Modifier.height(10.dp))
                        HorizontalDivider()
                        Spacer(Modifier.height(8.dp))
                        Text("${brand.aiProvider} · ${brand.developerCredit}", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                    }
                }
            }
        }
    }
}
