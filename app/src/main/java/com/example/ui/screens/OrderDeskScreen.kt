package com.example.ui.screens

import androidx.compose.foundation.BorderStroke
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
import androidx.compose.material.icons.filled.AutoFixHigh
import androidx.compose.material.icons.filled.QrCode2
import androidx.compose.material.icons.filled.Search
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.example.data.model.AiUiState
import com.example.data.model.Order
import com.example.data.model.OrderStatuses
import com.example.ui.components.AiErrorBanner
import com.example.ui.components.BanglaQrOcrDialog
import com.example.ui.components.GlassCard
import com.example.ui.components.GradientActionButton
import com.example.ui.components.OrderStageTracker
import com.example.ui.components.StatusPill
import com.example.ui.theme.LocalBrandExtras
import com.example.ui.theme.MonoFontFamily
import com.example.ui.viewmodel.MainViewModel

@Composable
fun OrderDeskScreen(viewModel: MainViewModel) {
    val extras = LocalBrandExtras.current
    val catalog = viewModel.catalog
    val allOrders by viewModel.allOrders.collectAsStateWithLifecycle()
    val locations by viewModel.locations.collectAsStateWithLifecycle()
    val selectedLocationId by viewModel.selectedLocationId.collectAsStateWithLifecycle()
    val briefPolishState by viewModel.briefPolishState.collectAsStateWithLifecycle()
    val ocrState by viewModel.ocrState.collectAsStateWithLifecycle()

    val preService by viewModel.prefilledOrderService.collectAsStateWithLifecycle()
    val preBrief by viewModel.prefilledOrderBrief.collectAsStateWithLifecycle()
    val preBudget by viewModel.prefilledOrderBudget.collectAsStateWithLifecycle()

    var selectedServiceKey by remember { mutableStateOf(catalog.firstOrNull()?.key ?: "google_campaign") }
    var clientName by remember { mutableStateOf("") }
    var clientEmail by remember { mutableStateOf("") }
    var clientCompany by remember { mutableStateOf("") }
    var priority by remember { mutableStateOf("MEDIUM") }
    var budgetText by remember { mutableStateOf("1500") }
    var requirements by remember { mutableStateOf("") }

    var trxId by remember { mutableStateOf("") }
    var senderPhone by remember { mutableStateOf("") }
    var paidBdt by remember { mutableStateOf<Double?>(null) }
    var showQrForNewOrder by remember { mutableStateOf(false) }

    var payTargetOrder by remember { mutableStateOf<Order?>(null) }
    var lookupQuery by remember { mutableStateOf("") }
    var commentDrafts by remember { mutableStateOf<Map<String, String>>(emptyMap()) }
    var ratingDrafts by remember { mutableStateOf<Map<String, Int>>(emptyMap()) }
    var feedbackDrafts by remember { mutableStateOf<Map<String, String>>(emptyMap()) }
    var latestConfirmation by remember { mutableStateOf<String?>(null) }

    LaunchedEffect(preService, preBrief, preBudget) {
        if (preService != null || preBrief != null || preBudget != null) {
            preService?.let { selectedServiceKey = it }
            preBrief?.let { requirements = it }
            preBudget?.let { budgetText = it }
            viewModel.consumeOrderPrefill()
        }
    }

    val selectedService = catalog.firstOrNull { it.key == selectedServiceKey } ?: catalog.first()
    val visibleOrders = remember(allOrders, lookupQuery) {
        val q = lookupQuery.trim()
        if (q.isBlank() || q.equals("demo", ignoreCase = true)) {
            allOrders
        } else {
            allOrders.filter {
                it.ref.contains(q, ignoreCase = true) ||
                    it.clientEmail.contains(q, ignoreCase = true) ||
                    it.clientName.contains(q, ignoreCase = true)
            }
        }
    }

    LazyColumn(
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp)
    ) {
        item {
            Column {
                Text("Client Order Desk", style = MaterialTheme.typography.headlineMedium)
                Text(
                    "8-service catalog, AI brief polisher, Bangla QR OCR & 6-stage fulfillment tracker",
                    style = MaterialTheme.typography.bodySmall,
                    color = extras.muted
                )
            }
        }

        // Catalog horizontal strip
        item {
            Text("Service Catalog", style = MaterialTheme.typography.titleMedium)
            Spacer(Modifier.height(8.dp))
            Row(
                modifier = Modifier.horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                catalog.forEach { svc ->
                    val selected = svc.key == selectedServiceKey
                    Surface(
                        onClick = { selectedServiceKey = svc.key },
                        shape = RoundedCornerShape(14.dp),
                        color = if (selected) extras.primary.copy(alpha = 0.2f) else MaterialTheme.colorScheme.surface,
                        border = BorderStroke(1.dp, if (selected) extras.accent else MaterialTheme.colorScheme.outline),
                        modifier = Modifier.width(210.dp)
                    ) {
                        Column(modifier = Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                            Text(svc.name, style = MaterialTheme.typography.titleMedium, maxLines = 1)
                            Text(
                                "$${svc.basePrice.toInt()} ${svc.unit} · ${svc.defaultSlaHours}h SLA",
                                style = MaterialTheme.typography.labelSmall.copy(fontFamily = MonoFontFamily),
                                color = extras.accent
                            )
                            Text(svc.description, style = MaterialTheme.typography.bodySmall, color = extras.muted, maxLines = 2)
                        }
                    }
                }
            }
        }

        // New Order Form
        item {
            GlassCard(highlightBorder = true) {
                Text("Place Order: ${selectedService.name}", style = MaterialTheme.typography.titleMedium)
                Text(
                    "Base Fee: $${selectedService.basePrice.toInt()} USD (৳${(selectedService.basePrice * 122).toInt()} BDT)",
                    style = MaterialTheme.typography.bodySmall,
                    color = extras.emerald
                )
                Spacer(Modifier.height(10.dp))

                OutlinedTextField(
                    value = clientName,
                    onValueChange = { clientName = it },
                    label = { Text("Client Name *") },
                    modifier = Modifier.fillMaxWidth().testTag("order_client_name_input"),
                    singleLine = true
                )
                Spacer(Modifier.height(8.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    OutlinedTextField(
                        value = clientEmail,
                        onValueChange = { clientEmail = it },
                        label = { Text("Client Email *") },
                        modifier = Modifier.weight(1f).testTag("order_client_email_input"),
                        singleLine = true
                    )
                    OutlinedTextField(
                        value = clientCompany,
                        onValueChange = { clientCompany = it },
                        label = { Text("Company") },
                        modifier = Modifier.weight(1f),
                        singleLine = true
                    )
                }
                Spacer(Modifier.height(8.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                    OutlinedTextField(
                        value = budgetText,
                        onValueChange = { budgetText = it },
                        label = { Text("Monthly Ad Budget ($)") },
                        modifier = Modifier.weight(1f),
                        singleLine = true
                    )
                }
                Spacer(Modifier.height(8.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.horizontalScroll(rememberScrollState())) {
                    listOf("LOW", "MEDIUM", "HIGH", "URGENT").forEach { pr ->
                        FilterChip(selected = priority == pr, onClick = { priority = pr }, label = { Text(pr) })
                    }
                }
                Spacer(Modifier.height(8.dp))
                OutlinedTextField(
                    value = requirements,
                    onValueChange = { requirements = it },
                    label = { Text("Campaign Requirements / Creative Brief") },
                    modifier = Modifier.fillMaxWidth().testTag("order_brief_input"),
                    minLines = 3
                )
                Spacer(Modifier.height(8.dp))

                Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.fillMaxWidth()) {
                    OutlinedButton(
                        onClick = {
                            viewModel.polishOrderBrief(requirements) { polished ->
                                requirements = polished
                            }
                        },
                        enabled = briefPolishState !is AiUiState.Loading,
                        modifier = Modifier.weight(1f).testTag("polish_brief_button")
                    ) {
                        Icon(Icons.Default.AutoFixHigh, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(4.dp))
                        Text(if (briefPolishState is AiUiState.Loading) "Polishing..." else "AI Polish Brief")
                    }
                    OutlinedButton(
                        onClick = {
                            viewModel.resetOcrState()
                            showQrForNewOrder = true
                        },
                        modifier = Modifier.weight(1f).testTag("attach_qr_payment_button")
                    ) {
                        Icon(Icons.Default.QrCode2, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(4.dp))
                        Text(if (trxId.isBlank()) "Bangla QR Pay" else "Paid: $trxId")
                    }
                }

                if (briefPolishState is AiUiState.Error) {
                    Spacer(Modifier.height(8.dp))
                    AiErrorBanner((briefPolishState as AiUiState.Error).message)
                }

                Spacer(Modifier.height(10.dp))
                GradientActionButton(
                    text = "Submit Order to Agency Desk",
                    enabled = clientName.isNotBlank() && clientEmail.isNotBlank(),
                    onClick = {
                        val loc = selectedLocationId.ifBlank { locations.firstOrNull()?.id }
                        viewModel.placeOrder(
                            clientName = clientName,
                            clientEmail = clientEmail,
                            clientCompany = clientCompany,
                            locationId = loc,
                            serviceKey = selectedServiceKey,
                            priority = priority,
                            budget = budgetText.toDoubleOrNull() ?: 0.0,
                            requirements = requirements,
                            transactionId = trxId,
                            senderPhone = senderPhone,
                            amountBdt = paidBdt
                        ) { order, reply ->
                            latestConfirmation = "${order.ref}: $reply"
                            requirements = ""
                            trxId = ""
                            senderPhone = ""
                            paidBdt = null
                        }
                    },
                    modifier = Modifier.fillMaxWidth(),
                    testTag = "submit_order_button"
                )

                if (latestConfirmation != null) {
                    Spacer(Modifier.height(8.dp))
                    Surface(
                        shape = RoundedCornerShape(10.dp),
                        color = extras.emerald.copy(alpha = 0.14f),
                        border = BorderStroke(1.dp, extras.emerald.copy(alpha = 0.35f))
                    ) {
                        Text(latestConfirmation ?: "", style = MaterialTheme.typography.bodySmall, color = extras.emerald, modifier = Modifier.padding(10.dp))
                    }
                }
            }
        }

        // Order Lookup
        item {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(
                    value = lookupQuery,
                    onValueChange = { lookupQuery = it },
                    leadingIcon = { Icon(Icons.Default.Search, contentDescription = null) },
                    placeholder = { Text("Track by Ref (ORD-2026-...) or Email") },
                    modifier = Modifier.weight(1f).testTag("order_lookup_input"),
                    singleLine = true
                )
                OutlinedButton(onClick = { lookupQuery = "demo" }) {
                    Text("All")
                }
            }
        }

        // Order Cards with 6-stage tracker
        items(visibleOrders, key = { it.id }) { rawOrder ->
            val order = remember(rawOrder) { rawOrder.publicView() }
            GlassCard {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Column(modifier = Modifier.weight(1f)) {
                        Text(order.ref, style = MaterialTheme.typography.labelLarge.copy(fontFamily = MonoFontFamily), color = extras.accent)
                        Text("${order.clientName} · ${order.clientCompany ?: "Client"}", style = MaterialTheme.typography.titleMedium)
                    }
                    Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        StatusPill(order.status)
                        StatusPill(order.paymentStatus)
                    }
                }

                Spacer(Modifier.height(6.dp))
                Text(
                    "Service: ${order.serviceType} · Fee $${order.subtotal().toInt()} · SLA ${order.slaHours}h",
                    style = MaterialTheme.typography.bodySmall,
                    color = extras.muted
                )
                if (order.requirements.isNotBlank()) {
                    Spacer(Modifier.height(4.dp))
                    Text(order.requirements, style = MaterialTheme.typography.bodySmall, maxLines = 3)
                }

                Spacer(Modifier.height(8.dp))
                OrderStageTracker(order.status)

                if (!order.deliveryNote.isNullOrBlank()) {
                    Surface(
                        shape = RoundedCornerShape(10.dp),
                        color = extras.emerald.copy(alpha = 0.12f),
                        modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp)
                    ) {
                        Text("Delivery Note: ${order.deliveryNote}", style = MaterialTheme.typography.bodySmall, color = extras.emerald, modifier = Modifier.padding(10.dp))
                    }
                }

                // Public timeline events
                if (order.timeline.isNotEmpty()) {
                    Spacer(Modifier.height(6.dp))
                    order.timeline.takeLast(3).forEach { ev ->
                        Text("• [${ev.actor}] ${ev.title}: ${ev.message}", style = MaterialTheme.typography.bodySmall, color = extras.muted)
                    }
                }

                Spacer(Modifier.height(8.dp))
                HorizontalDivider()
                Spacer(Modifier.height(8.dp))

                // Pay Now button if unpaid
                if (order.paymentStatus == "UNPAID" && order.status != OrderStatuses.CANCELLED) {
                    OutlinedButton(
                        onClick = {
                            viewModel.resetOcrState()
                            payTargetOrder = order
                        },
                        modifier = Modifier.fillMaxWidth().testTag("pay_order_${order.ref}")
                    ) {
                        Icon(Icons.Default.QrCode2, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(6.dp))
                        Text("Pay via Bangla QR + Receipt OCR")
                    }
                    Spacer(Modifier.height(8.dp))
                }

                // Client tweak / comment box
                if (order.status != OrderStatuses.CANCELLED && order.status != OrderStatuses.COMPLETED) {
                    val draft = commentDrafts[order.id] ?: ""
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                        OutlinedTextField(
                            value = draft,
                            onValueChange = { commentDrafts = commentDrafts + (order.id to it) },
                            placeholder = {
                                Text(if (order.status == OrderStatuses.DELIVERED) "Request revision / tweak..." else "Message specialist...")
                            },
                            modifier = Modifier.weight(1f),
                            singleLine = true
                        )
                        Button(
                            onClick = {
                                viewModel.addOrderComment(order, draft)
                                commentDrafts = commentDrafts - order.id
                            },
                            enabled = draft.isNotBlank(),
                            colors = ButtonDefaults.buttonColors(containerColor = extras.primary)
                        ) {
                            Text("Send")
                        }
                    }
                }

                // 5-star confirmation on DELIVERED orders
                if (order.status == OrderStatuses.DELIVERED) {
                    Spacer(Modifier.height(10.dp))
                    val rating = ratingDrafts[order.id] ?: 5
                    val fb = feedbackDrafts[order.id] ?: ""
                    Text("Confirm Delivery & Rate Campaign", style = MaterialTheme.typography.labelLarge, color = extras.emerald)
                    Row {
                        (1..5).forEach { star ->
                            IconButton(onClick = { ratingDrafts = ratingDrafts + (order.id to star) }) {
                                Icon(
                                    Icons.Default.Star,
                                    contentDescription = "Rate $star stars",
                                    tint = if (star <= rating) extras.amber else extras.muted
                                )
                            }
                        }
                    }
                    OutlinedTextField(
                        value = fb,
                        onValueChange = { feedbackDrafts = feedbackDrafts + (order.id to it) },
                        placeholder = { Text("Optional review feedback...") },
                        modifier = Modifier.fillMaxWidth()
                    )
                    Spacer(Modifier.height(6.dp))
                    Button(
                        onClick = { viewModel.confirmOrderDelivery(order, rating, fb) },
                        colors = ButtonDefaults.buttonColors(containerColor = extras.emerald),
                        modifier = Modifier.fillMaxWidth().testTag("confirm_delivery_${order.ref}")
                    ) {
                        Text("Confirm Delivery (${rating}★)")
                    }
                }
            }
        }
    }

    if (showQrForNewOrder) {
        BanglaQrOcrDialog(
            expectedUsd = selectedService.basePrice,
            ocrState = ocrState,
            onScanReceipt = { bmp, sms, bdt -> viewModel.scanBanglaReceipt(bmp, sms, bdt) },
            onApplyPayment = { t, phone, bdt ->
                trxId = t
                senderPhone = phone
                paidBdt = bdt
                showQrForNewOrder = false
                viewModel.showToast("Payment TrxID $t attached to order draft")
            },
            onDismiss = { showQrForNewOrder = false }
        )
    }

    val payingOrder = payTargetOrder
    if (payingOrder != null) {
        BanglaQrOcrDialog(
            expectedUsd = payingOrder.subtotal().takeIf { it > 0 } ?: 147.0,
            ocrState = ocrState,
            onScanReceipt = { bmp, sms, bdt -> viewModel.scanBanglaReceipt(bmp, sms, bdt) },
            onApplyPayment = { t, phone, bdt ->
                viewModel.submitOrderPayment(payingOrder, t, phone, bdt)
                payTargetOrder = null
            },
            onDismiss = { payTargetOrder = null }
        )
    }
}
