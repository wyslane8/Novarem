package com.novarem.app

import retrofit2.Retrofit
import retrofit2.converter.gson.GsonConverterFactory
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.Header
import retrofit2.http.POST

data class LoginRequest(
    val email: String,
    val mot_de_passe: String
)
data class LoginResponse(
    val token: String,
    val role: String
)
data class AnnonceRequest(
    val titre: String,
    val description: String,
    val type_annonce: String,
    val prix_vente: Double
)
data class ScoreResponse(
    val score: Int
)
data class DepotRequest(
    val annonce_id: Int
)
interface ApiService {

    @POST("login")
    suspend fun login(
        @Body request: LoginRequest
    ): LoginResponse

    @POST("annonces")
    suspend fun creerAnnonce(
        @Header("Authorization") token: String,
        @Body annonce: AnnonceRequest
    ): retrofit2.Response<okhttp3.ResponseBody>

    @GET("score")
    suspend fun obtenirScore(
        @Header("Authorization") token: String
    ): ScoreResponse

    @POST("depotconteneurs")
    suspend fun demanderDepot(
        @Header("Authorization") token: String,
        @Body depot: DepotRequest
    ): retrofit2.Response<okhttp3.ResponseBody>
}
object RetrofitClient {

    private const val BASE_URL = "http://10.0.2.2:8080/"

    val api: ApiService by lazy {
        Retrofit.Builder()
            .baseUrl(BASE_URL)
            .addConverterFactory(GsonConverterFactory.create())
            .build()
            .create(ApiService::class.java)
    }
}
