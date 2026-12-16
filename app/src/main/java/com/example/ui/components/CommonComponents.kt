package com.example.ui.components

import android.graphics.Bitmap
import android.graphics.ImageDecoder
import android.net.Uri
import android.os.Build
import android.provider.MediaStore
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.DocumentScanner
import androidx.compose.material.icons.filled.ErrorOutline
import androidx.compose.material.icons.filled.PhotoLibrary
import androidx.compose.material.icons.filled.QrCode2
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import com.example.R
import com.example.data.model.AiUiState
import com.example.data.model.OcrReceiptResult
import com.example.data.model.OrderStatuses
import com.example.ui.theme.LocalBrandExtras
import com.example.ui.theme.MonoFontFamily

@Composable
fun GlassCard(
    modifier: Modifier = Modifier,
    highlightBorder: Boolean = false,
    content: @Composable ColumnScope.() -> Unit
) {
    val extras = LocalBrandExtras.current
    val borderColor = if (highlightBorder) extras.accent.copy(alpha = 0.45f) else MaterialTheme.colorScheme.outline
    Card(
        modifier = modifier.fillMaxWidth(),
        shape = MaterialTheme.shapes.medium,
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        border = BorderStroke(1.dp, borderColor),
        elevation = CardDefaults.cardElevation(defaultElevation = 4.dp)
    ) {
        Column(modifier = Modifier.padding(16.dp), content = content)
    }
}

@Composable
fun GradientActionButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    testTag: String = ""
) {
    val extras = LocalBrandExtras.current
    val brush = Brush.horizontalGradient(listOf(extras.accent, extras.primary, extras.coral))
    Surface(
        onClick = onClick,
        enabled = enabled,
        shape = RoundedCornerShape(12.dp),
        color = Color.Transparent,
        modifier = modifier
            .then(if (testTag.isNotEmpty()) Modifier.testTag(testTag) else Modifier)
            .clip(RoundedCornerShape(12.dp))
            .background(if (enabled) brush else Brush.horizontalGradient(listOf(Color.Gray, Color.DarkGray)))
    ) {
        Box(
            modifier = Modifier.padding(horizontal = 16.dp, vertical = 12.dp),
            contentAlignment = Alignment.Center
        ) {
            Text(
                text = text,
                style = MaterialTheme.typography.labelLarge,
                color = Color.White,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis
            )
        }
    }
}

@Composable
fun StatusPill(status: String, modifier: Modifier = Modifier) {
    val extras = LocalBrandExtras.current
    val (bg, fg) = when (status.uppercase()) {
        "ACTIVE", "CONNECTED", "OPERATIONAL", "PAID", "DELIVERED", "COMPLETED" ->
            extras.emerald.copy(alpha = 0.16f) to extras.emerald
        "PAUSED", "DEGRADED", "PENDING_VERIFICATION", "REVIEW", "QUEUED", "IN_PROGRESS" ->
            extras.amber.copy(alpha = 0.16f) to extras.amber
        "NEEDS_REAUTH", "PROBE_FAILED", "CANCELLED", "UNPAID" ->
            extras.danger.copy(alpha = 0.16f) to extras.danger
        else ->
            extras.muted.copy(alpha = 0.16f) to extras.muted
    }
    Surface(
        modifier = modifier,
        shape = RoundedCornerShape(999.dp),
        color = bg,
        border = BorderStroke(1.dp, fg.copy(alpha = 0.35f))
    ) {
        Text(
            text = status.replace("_", " "),
            style = MaterialTheme.typography.labelSmall,
            color = fg,
            modifier = Modifier.padding(horizontal = 9.dp, vertical = 4.dp),
            maxLines = 1
        )
    }
}

@Composable
fun PlatformPill(platform: String) {
    val (bg, fg, label) = when (platform.lowercase()) {
        "google" -> Triple(Color(0x264285F4), Color(0xFF8AB4F8), "GOOGLE")
        "facebook", "meta" -> Triple(Color(0x261877F2), Color(0xFF7BAAF7), "META")
        "tiktok" -> Triple(Color(0x2622D3EE), Color(0xFF67E8F9), "TIKTOK")
        "linkedin" -> Triple(Color(0x260A66C2), Color(0xFF7AA7E0), "LINKEDIN")
        else -> Triple(Color(0x2694A3B8), Color(0xFF94A3B8), platform.uppercase())
    }
    Surface(shape = RoundedCornerShape(7.dp), color = bg) {
        Text(
            text = label,
            style = MaterialTheme.typography.labelSmall,
            color = fg,
            modifier = Modifier.padding(horizontal = 8.dp, vertical = 3.dp)
        )
    }
}

@Composable
fun KpiTile(
    label: String,
    value: String,
    sub: String,
    modifier: Modifier = Modifier,
    valueColor: Color = LocalBrandExtras.current.accent
) {
    GlassCard(modifier = modifier) {
        Text(
            text = label.uppercase(),
            style = MaterialTheme.typography.labelSmall,
            color = LocalBrandExtras.current.muted
        )
        Spacer(Modifier.height(6.dp))
        Text(
            text = value,
            style = MaterialTheme.typography.headlineMedium.copy(fontFamily = MonoFontFamily),
            color = valueColor,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis
        )
        Spacer(Modifier.height(4.dp))
        Text(
            text = sub,
            style = MaterialTheme.typography.bodySmall,
            color = LocalBrandExtras.current.muted,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis
        )
    }
}

@Composable
fun OrderStageTracker(currentStatus: String) {
    val extras = LocalBrandExtras.current
    val stages = OrderStatuses.STAGE_ORDER
    val currentIdx = stages.indexOf(currentStatus.uppercase()).let { if (it < 0) 0 else it }

    Row(
        modifier = Modifier
            .fillMaxWidth()
            .horizontalScroll(rememberScrollState())
            .padding(vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        stages.forEachIndexed { idx, st ->
            val done = idx <= currentIdx
            val isCurrent = idx == currentIdx
            Column(
                horizontalAlignment = Alignment.CenterHorizontally,
                modifier = Modifier.width(86.dp)
            ) {
                Box(
                    modifier = Modifier
                        .size(28.dp)
                        .clip(CircleShape)
                        .background(
                            if (done) Brush.linearGradient(listOf(extras.primary, extras.accent))
                            else Brush.linearGradient(listOf(Color(0xFF283248), Color(0xFF283248)))
                        )
                        .border(
                            width = if (isCurrent) 2.dp else 1.dp,
                            color = if (isCurrent) extras.accent else Color.White.copy(alpha = 0.16f),
                            shape = CircleShape
                        ),
                    contentAlignment = Alignment.Center
                ) {
                    if (done && !isCurrent) {
                        Icon(Icons.Default.CheckCircle, contentDescription = null, tint = Color.White, modifier = Modifier.size(16.dp))
                    } else {
                        Text("${idx + 1}", style = MaterialTheme.typography.labelSmall, color = Color.White)
                    }
                }
                Spacer(Modifier.height(4.dp))
                Text(
                    text = OrderStatuses.STAGE_LABELS[st] ?: st,
                    style = MaterialTheme.typography.bodySmall,
                    color = if (isCurrent) MaterialTheme.colorScheme.onSurface else extras.muted,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis
                )
            }
            if (idx < stages.lastIndex) {
                Box(
                    modifier = Modifier
                        .width(20.dp)
                        .height(2.dp)
                        .background(if (idx < currentIdx) extras.accent else Color.White.copy(alpha = 0.14f))
                )
            }
        }
    }
}

@Composable
fun AiErrorBanner(message: String) {
    val extras = LocalBrandExtras.current
    Surface(
        shape = RoundedCornerShape(12.dp),
        color = extras.danger.copy(alpha = 0.12f),
        border = BorderStroke(1.dp, extras.danger.copy(alpha = 0.4f)),
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier.padding(12.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Icon(Icons.Default.ErrorOutline, contentDescription = "Error", tint = extras.danger)
            Text(text = message, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurface)
        }
    }
}

@Composable
fun BanglaQrOcrDialog(
    expectedUsd: Double,
    ocrState: AiUiState<OcrReceiptResult>,
    onScanReceipt: (Bitmap?, String, Double) -> Unit,
    onApplyPayment: (trxId: String, senderPhone: String, amountBdt: Double) -> Unit,
    onDismiss: () -> Unit
) {
    val context = LocalContext.current
    val extras = LocalBrandExtras.current
    val expectedBdt = (expectedUsd.takeIf { it > 0 } ?: 147.0) * 122.0
    var trxId by remember { mutableStateOf("") }
    var senderPhone by remember { mutableStateOf("") }
    var amountBdtText by remember { mutableStateOf(expectedBdt.toInt().toString()) }
    var smsText by remember { mutableStateOf("") }
    var selectedBitmap by remember { mutableStateOf<Bitmap?>(null) }

    val picker = rememberLauncherForActivityResult(ActivityResultContracts.PickVisualMedia()) { uri: Uri? ->
        if (uri != null) {
            val bmp = decodeBitmapFromUri(context, uri)
            selectedBitmap = bmp
            if (bmp != null) {
                onScanReceipt(bmp, smsText, expectedBdt)
            }
        }
    }

    // Apply OCR output automatically once available
    if (ocrState is AiUiState.Success) {
        val r = ocrState.data
        if (trxId.isBlank() && r.transactionId.isNotBlank()) trxId = r.transactionId
        if (senderPhone.isBlank() && r.senderPhone.isNotBlank()) senderPhone = r.senderPhone
        if (r.amountBdt > 0) amountBdtText = r.amountBdt.toInt().toString()
    }

    Dialog(onDismissRequest = onDismiss) {
        GlassCard(highlightBorder = true) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Icon(Icons.Default.QrCode2, contentDescription = "Bangla QR", tint = extras.accent)
                    Text("Bangla QR & Receipt OCR", style = MaterialTheme.typography.titleLarge)
                }
                Text(
                    "Scan Bangla QR via Pathao Pay, bKash, Nagad, Rocket, or Upay (1 USD = 122 BDT · Due: ৳${expectedBdt.toInt()} BDT)",
                    style = MaterialTheme.typography.bodySmall,
                    color = extras.muted
                )
                Image(
                    painter = painterResource(id = R.drawable.payment_qr),
                    contentDescription = "Bangla QR Payment Code",
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(180.dp)
                        .clip(RoundedCornerShape(12.dp))
                        .background(Color.White),
                    contentScale = ContentScale.Fit
                )

                Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.fillMaxWidth()) {
                    OutlinedButton(
                        onClick = {
                            picker.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
                        },
                        modifier = Modifier.weight(1f).testTag("pick_receipt_button")
                    ) {
                        Icon(Icons.Default.PhotoLibrary, contentDescription = null, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(6.dp))
                        Text("Pick Receipt Photo", maxLines = 1, overflow = TextOverflow.Ellipsis)
                    }
                }

                OutlinedTextField(
                    value = smsText,
                    onValueChange = { smsText = it },
                    label = { Text("Or Paste bKash/Nagad/Pathao SMS Text") },
                    placeholder = { Text("e.g. TrxID PTH9847261A Tk 48,434 from 01755675963") },
                    modifier = Modifier.fillMaxWidth(),
                    maxLines = 3
                )

                OutlinedButton(
                    onClick = { onScanReceipt(selectedBitmap, smsText, expectedBdt) },
                    enabled = (selectedBitmap != null || smsText.isNotBlank()) && ocrState !is AiUiState.Loading,
                    modifier = Modifier.fillMaxWidth().testTag("run_ocr_button")
                ) {
                    Icon(Icons.Default.DocumentScanner, contentDescription = null, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(6.dp))
                    Text("Extract TrxID with Gemini Vision OCR")
                }

                when (ocrState) {
                    is AiUiState.Loading -> {
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                            Text("Scanning Bangla QR receipt...", style = MaterialTheme.typography.bodySmall)
                        }
                    }
                    is AiUiState.Error -> AiErrorBanner(ocrState.message)
                    is AiUiState.Success -> {
                        val r = ocrState.data
                        Surface(
                            shape = RoundedCornerShape(10.dp),
                            color = extras.emerald.copy(alpha = 0.12f),
                            border = BorderStroke(1.dp, extras.emerald.copy(alpha = 0.35f))
                        ) {
                            Text(
                                "${r.gateway} detected (${r.confidence}) · ${r.engine}",
                                style = MaterialTheme.typography.bodySmall,
                                color = extras.emerald,
                                modifier = Modifier.padding(10.dp)
                            )
                        }
                    }
                    else -> {}
                }

                HorizontalDivider()

                OutlinedTextField(
                    value = trxId,
                    onValueChange = { trxId = it },
                    label = { Text("Transaction ID (TrxID)") },
                    modifier = Modifier.fillMaxWidth().testTag("trx_id_input"),
                    singleLine = true
                )
                OutlinedTextField(
                    value = senderPhone,
                    onValueChange = { senderPhone = it },
                    label = { Text("Sender Wallet Phone") },
                    placeholder = { Text("017XXXXXXXX") },
                    modifier = Modifier.fillMaxWidth().testTag("sender_phone_input"),
                    singleLine = true
                )
                OutlinedTextField(
                    value = amountBdtText,
                    onValueChange = { amountBdtText = it },
                    label = { Text("Amount Paid (BDT ৳)") },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true
                )

                Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
                    OutlinedButton(onClick = onDismiss, modifier = Modifier.weight(1f)) {
                        Text("Close")
                    }
                    Button(
                        onClick = {
                            onApplyPayment(
                                trxId.trim(),
                                senderPhone.trim(),
                                amountBdtText.toDoubleOrNull() ?: expectedBdt
                            )
                        },
                        enabled = trxId.isNotBlank(),
                        colors = ButtonDefaults.buttonColors(containerColor = extras.primary),
                        modifier = Modifier.weight(1f).testTag("apply_payment_button")
                    ) {
                        Text("Apply Payment")
                    }
                }
            }
        }
    }
}

fun decodeBitmapFromUri(context: android.content.Context, uri: Uri): Bitmap? {
    return runCatching {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            val src = ImageDecoder.createSource(context.contentResolver, uri)
            ImageDecoder.decodeBitmap(src) { decoder, info, _ ->
                val maxDim = 1280
                val w = info.size.width
                val h = info.size.height
                if (w > maxDim || h > maxDim) {
                    val scale = maxDim.toFloat() / maxOf(w, h)
                    decoder.setTargetSize((w * scale).toInt(), (h * scale).toInt())
                }
                decoder.isMutableRequired = true
            }
        } else {
            @Suppress("DEPRECATION")
            MediaStore.Images.Media.getBitmap(context.contentResolver, uri)
        }
    }.getOrNull()
}
