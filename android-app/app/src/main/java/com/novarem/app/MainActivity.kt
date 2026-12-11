
package com.novarem.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.novarem.app.ui.theme.NovaremTheme

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()

        setContent {
            NovaremTheme {
                Scaffold(modifier = Modifier.fillMaxSize()) { innerPadding ->
                    NovaremApp(
                        modifier = Modifier.padding(innerPadding)
                    )
                }
            }
        }
    }
}

@Composable
fun NovaremApp(modifier: Modifier = Modifier) {
    var currentScreen by remember { mutableStateOf("login") }
    var authToken by remember { mutableStateOf("") }

    when (currentScreen) {
        "login" -> LoginScreen(
            onLoginSuccess = { token ->
                authToken = token
                currentScreen = "home"
            },
            modifier = modifier
        )

        "home" -> HomeScreen(
            authToken = authToken,
            onCreateAnnouncement = {
                currentScreen = "announcement"
            },
            onContainerRequest = {
                currentScreen = "container"
            },
            modifier = modifier
        )

        "announcement" -> AnnouncementScreen(
            authToken = authToken,
            onBack = {
                currentScreen = "home"
            },
            modifier = modifier
        )

        "container" -> ContainerRequestScreen(
            authToken = authToken,
            onBack = {
                currentScreen = "home"
            },
            modifier = modifier
        )
    }
}

@Composable
fun HomeScreen(
    authToken: String,
    onCreateAnnouncement: () -> Unit,
    onContainerRequest: () -> Unit,
    modifier: Modifier = Modifier
) {
    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(24.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        Text(
            text = "Novarem",
            style = MaterialTheme.typography.headlineLarge,
            fontWeight = FontWeight.Bold
        )

        Text(text = "Donnez une seconde vie aux objets.")

        Spacer(modifier = Modifier.height(8.dp))

        Card {
            Column(modifier = Modifier.padding(16.dp)) {
                Text(
                    text = "Mon Upcycling Score",
                    style = MaterialTheme.typography.titleMedium
                )

                Text(
                    text = "0 points",
                    style = MaterialTheme.typography.headlineMedium,
                    fontWeight = FontWeight.Bold
                )

                Text(
                    text = "Votre impact environnemental apparaîtra ici."
                )
            }
        }

        Text(
            text = "Que souhaitez-vous faire ?",
            style = MaterialTheme.typography.titleLarge
        )

        Card {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .clickable { onCreateAnnouncement() }
                    .padding(16.dp)
            ) {
                Text(
                    text = "Déposer une annonce",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold
                )

                Text(
                    text = "Donnez ou vendez un objet dont vous n'avez plus besoin."
                )
            }
        }

        Card {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .clickable { onContainerRequest() }
                    .padding(16.dp)
            ) {
                Text(
                    text = "Demander un dépôt en conteneur",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold
                )

                Text(
                    text = "Demandez à déposer un objet dans un conteneur adapté."
                )
            }
        }
    }
}

@Composable
fun AnnouncementScreen(
    authToken: String,
    onBack: () -> Unit,
    modifier: Modifier = Modifier
) {
    var title by remember { mutableStateOf("") }
    var description by remember { mutableStateOf("") }
    var category by remember { mutableStateOf("") }
    var price by remember { mutableStateOf("") }
    var isPublished by remember { mutableStateOf(false) }

    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(24.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        Text(
            text = "Nouvelle annonce",
            style = MaterialTheme.typography.headlineMedium,
            fontWeight = FontWeight.Bold
        )

        Text(text = "Partagez un objet et donnez-lui une seconde vie.")

        OutlinedTextField(
            value = title,
            onValueChange = { title = it },
            label = { Text("Titre de l'objet") },
            modifier = Modifier.fillMaxWidth(),
            singleLine = true
        )

        OutlinedTextField(
            value = description,
            onValueChange = { description = it },
            label = { Text("Description") },
            modifier = Modifier.fillMaxWidth(),
            minLines = 3
        )

        OutlinedTextField(
            value = category,
            onValueChange = { category = it },
            label = { Text("Catégorie") },
            modifier = Modifier.fillMaxWidth(),
            singleLine = true
        )

        OutlinedTextField(
            value = price,
            onValueChange = { price = it },
            label = { Text("Prix (facultatif)") },
            modifier = Modifier.fillMaxWidth(),
            singleLine = true
        )

        Button(
            onClick = { isPublished = true },
            modifier = Modifier.fillMaxWidth(),
            enabled = title.isNotBlank() && description.isNotBlank()
        ) {
            Text("Publier mon annonce")
        }

        if (isPublished) {
            Text(
                text = "Votre annonce a été préparée !",
                color = MaterialTheme.colorScheme.primary,
                fontWeight = FontWeight.Bold
            )
        }

        Button(
            onClick = onBack,
            modifier = Modifier.fillMaxWidth()
        ) {
            Text("Retour à l'accueil")
        }
    }
}

@Composable
fun ContainerRequestScreen(
    authToken: String,
    onBack: () -> Unit,
    modifier: Modifier = Modifier
) {
    var title by remember { mutableStateOf("") }
    var description by remember { mutableStateOf("") }
    var category by remember { mutableStateOf("") }
    var location by remember { mutableStateOf("") }
    var isSent by remember { mutableStateOf(false) }

    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(24.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        Text(
            text = "Demande de dépôt",
            style = MaterialTheme.typography.headlineMedium,
            fontWeight = FontWeight.Bold
        )

        Text(
            text = "Décrivez l'objet que vous souhaitez déposer."
        )

        OutlinedTextField(
            value = title,
            onValueChange = { title = it },
            label = { Text("Nom de l'objet") },
            modifier = Modifier.fillMaxWidth(),
            singleLine = true
        )

        OutlinedTextField(
            value = description,
            onValueChange = { description = it },
            label = { Text("Description et état de l'objet") },
            modifier = Modifier.fillMaxWidth(),
            minLines = 3
        )

        OutlinedTextField(
            value = category,
            onValueChange = { category = it },
            label = { Text("Catégorie de l'objet") },
            modifier = Modifier.fillMaxWidth(),
            singleLine = true
        )

        OutlinedTextField(
            value = location,
            onValueChange = { location = it },
            label = { Text("Lieu de dépôt souhaité") },
            modifier = Modifier.fillMaxWidth(),
            singleLine = true
        )

        Button(
            onClick = { isSent = true },
            modifier = Modifier.fillMaxWidth(),
            enabled = title.isNotBlank() &&
                    description.isNotBlank() &&
                    category.isNotBlank() &&
                    location.isNotBlank()
        ) {
            Text("Envoyer ma demande")
        }

        if (isSent) {
            Text(
                text = "Votre demande a été préparée !",
                color = MaterialTheme.colorScheme.primary,
                fontWeight = FontWeight.Bold
            )
        }

        Button(
            onClick = onBack,
            modifier = Modifier.fillMaxWidth()
        ) {
            Text("Retour à l'accueil")
        }
    }
}
